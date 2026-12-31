<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppSelect from "@/components/AppSelect.vue";
import {
  getPurchases, getPurchase, addPurchase, voidPurchase,
  getSupplier, getProduct, getBranch, getProductUnit,
} from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import { useAuthStore } from "@/stores/auth.js";
import { currencyLabel } from "@/composables/currency.js";
import type { Purchase, PurchaseDetail } from "@/types/purchase";
// import type { ProductUnitResponse } from "@/types/productUnit";
import type { ProductUnitResponse } from "@/types/product_unit";
import type { Supplier } from "@/types/supplier";
import type { Product } from "@/types/product";
import type { Branch } from "@/types/branch.js";
import type { SelectOption } from "@/types/api.js";
import AppDatePicker from "@/components/AppDatePicker.vue";

const auth = useAuthStore();
const money = (v: number) => `${Number(v).toFixed(2)} ${currencyLabel(auth.currencySymbol)}`;

const columns = [
  { prop: "purchase_date", label: "កាលបរិច្ឆេទ", minWidth: 130 },
  { prop: "supplier_name", label: "អ្នកផ្គត់ផ្គង់", minWidth: 160 },
  { prop: "total", label: "សរុប", slot: "total", width: 140, align: "right" },
  { prop: "branch_name", label: "សាខា", minWidth: 150 },
  { prop: "status", label: "ស្ថានភាព", slot: "status", width: 120, align: "center" },
];

/* ---------- list ---------- */
const purchases = ref<Purchase[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const branches = ref<SelectOption[]>([]);
const branch_id = ref<number | null>(null);
const range = ref<[string, string] | null>(null);

const fetchPurchases = async () => {
  loading.value = true;
  try {
    const res = await getPurchases({
      page: page.value,
      page_size: pageSize.value,
      branch_id: branch_id.value,
      date_from: range.value?.[0],
      date_to: range.value?.[1],
    });
    purchases.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const fetchBranch = async () => {
  try {
    const res = await getBranch();
    branches.value = (res.data.data ?? []).map((r: Branch) => ({ label: r.name, value: r.id }));
  } catch (e) {
    showError(e);
  }
};

const onSearch = () => {
  page.value = 1;
  fetchPurchases();
};

const onReset = () => {
  branch_id.value = null;
  range.value = null;
  onSearch();
};

/* ---------- detail ---------- */
const detailVisible = ref(false);
const detail = ref<PurchaseDetail | null>(null);

const openDetail = async (row: Purchase) => {
  try {
    const res = await getPurchase(row.id);
    detail.value = res.data.data;
    detailVisible.value = true;
  } catch (e) {
    showError(e);
  }
};

/* ---------- void ---------- */
const onVoid = async (row: Purchase) => {
  try {
    await ElMessageBox.confirm(
      `តើអ្នកចង់លុបការទិញពី ${row.supplier_name} ថ្ងៃ ${row.purchase_date} មែនទេ?`,
      "បញ្ជាក់",
      { type: "warning", confirmButtonText: "លុប", cancelButtonText: "បោះបង់" },
    );
  } catch {
    return; // cancelled
  }
  try {
    await voidPurchase(row.id);
    ElMessage.success("បានលុបដោយជោគជ័យ");
    await fetchPurchases();
  } catch (e) {
    showError(e);
  }
};

/* ---------- add ---------- */
interface Line {
  product_id: number;
  unit_id: number;
  name: string;
  units: ProductUnitResponse[];
  qty: number;
  cost_price: number | null;
}

const dialogVisible = ref(false);
const submitting = ref(false);
const suppliers = ref<SelectOption[]>([]);
const productOptions = ref<Product[]>([]);
const picked = ref<Product | null>(null);
const form = reactive({
  branch_id: null as number | null,
  supplier_id: null as number | null,
  purchase_date: "",
  items: [] as Line[],
});

const grandTotal = computed(() =>
  form.items.reduce((s, l) => s + (l.qty || 0) * (l.cost_price || 0), 0),
);

const searchProducts = async (q: string) => {
  if (!form.branch_id) return;
  try {
    const params = { page: 1, page_size: 20, name: q.trim() || undefined, branch_id: form.branch_id };
    const res = await getProduct(params);
    productOptions.value = res.data.data ?? [];
  } catch (e) {
    showError(e);
  }
};

// suppliers and products belong to a branch
watch(() => form.branch_id, async (id) => {
  form.supplier_id = null;
  form.items = [];
  suppliers.value = [];
  productOptions.value = [];
  if (!id) return;
  searchProducts("");
  try {
    const res = await getSupplier({ page: 1, page_size: 100, branch_id: id });
    suppliers.value = (res.data.data ?? []).map((s: Supplier) => ({ label: s.name, value: s.id }));
  } catch (e) {
    showError(e);
  }
});

const isUsed = (productId: number, unitId: number, except?: Line) =>
  form.items.some((l) => l !== except && l.product_id === productId && l.unit_id === unitId);

const costOf = (units: ProductUnitResponse[], unitId: number) =>
  units.find((u) => u.unit_id === unitId)?.cost_price ?? null;

const addLine = async (p: Product | null) => {
  if (!p) return;
  picked.value = null;
  const branchId = form.branch_id;
  try {
    const res = await getProductUnit(p.id);
    if (form.branch_id !== branchId) return; // branch changed while loading

    const units: ProductUnitResponse[] = res.data.data ?? [];
    if (!units.length) return ElMessage.warning("ទំនិញនេះមិនទាន់មានឯកតាទេ");

    // base unit first, otherwise the next unit not yet in the list
    const free = units.filter((u) => !isUsed(p.id, u.unit_id));
    const unit = free.find((u) => u.unit_id === p.base_unit_id) ?? free[0];
    if (!unit) return ElMessage.warning("ទំនិញនេះមានក្នុងបញ្ជីរួចហើយ");

    form.items.push({
      product_id: p.id,
      unit_id: unit.unit_id,
      name: p.name,
      units,
      qty: 1,
      cost_price: unit.cost_price,
    });
  } catch (e) {
    showError(e);
  }
};

const onUnitChange = (line: Line) => {
  line.cost_price = costOf(line.units, line.unit_id);
};

const openAdd = () => {
  Object.assign(form, {
    branch_id: null,
    supplier_id: null,
    purchase_date: new Date().toLocaleDateString("en-CA"),
    items: [],
  });
  dialogVisible.value = true;
};

const submit = async () => {
  if (!form.branch_id) return ElMessage.warning("សូមជ្រើសរើសសាខា");
  if (!form.supplier_id) return ElMessage.warning("សូមជ្រើសរើសអ្នកផ្គត់ផ្គង់");
  if (!form.purchase_date) return ElMessage.warning("សូមជ្រើសរើសកាលបរិច្ឆេទ");
  if (!form.items.length) return ElMessage.warning("សូមបន្ថែមទំនិញ");
  if (form.items.some((l) => !(l.qty > 0))) return ElMessage.warning("ចំនួនត្រូវធំជាងសូន្យ");
  if (form.items.some((l) => l.cost_price == null)) return ElMessage.warning("ឯកតាខ្លះមិនទាន់មានតម្លៃដើម");

  submitting.value = true;
  try {
    await addPurchase(
      {
        supplier_id: form.supplier_id,
        purchase_date: form.purchase_date,
        items: form.items.map((l) => ({
          product_id: l.product_id,
          unit_id: l.unit_id,
          qty: l.qty,
        })),
      },
      form.branch_id,
    );
    ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    dialogVisible.value = false;
    await fetchPurchases();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchPurchases();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ការទិញចូល</span>
      <app-button style="background-color: yellow;" icon="Plus" @click="openAdd">បន្ថែម</app-button>
    </div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-select v-model="branch_id" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <el-date-picker v-model="range" size="small" type="daterange" value-format="YYYY-MM-DD"
            start-placeholder="ចាប់ពី" end-placeholder="ដល់" />
        </el-form-item>
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <app-table :data="purchases" :columns="columns" :loading="loading" :total="total"
        v-model:current-page="page" v-model:page-size="pageSize" show-index @page-change="fetchPurchases">
        <template #total="{ row }">{{ money(row.total) }}</template>
        <template #status="{ row }">
          <el-tag :type="row.status === 'void' ? 'info' : 'success'" size="small">
            {{ row.status === "void" ? "បានលុប" : "បានបញ្ចប់" }}
          </el-tag>
        </template>
        <template #actions="{ row }">
          <app-button icon="View" @click="openDetail(row as Purchase)">មើល</app-button>
          <app-button v-if="row.status !== 'void'" type="danger" icon="Delete" @click="onVoid(row as Purchase)">
            លុប
          </app-button>
        </template>
      </app-table>
    </div>

    <el-dialog v-model="dialogVisible" title="បន្ថែមការទិញចូល" width="80%">
      <el-form label-position="top" @submit.prevent>
        <el-row :gutter="20">
          <el-col :span="8">
<app-select v-model="form.branch_id" label="សាខា" :options="branches" placeholder="ជ្រើសរើសសាខា" />
          </el-col>
          <el-col :span="8">
 <app-select v-model="form.supplier_id" label="អ្នកផ្គត់ផ្គង់" :options="suppliers" placeholder="ជ្រើសរើសអ្នកផ្គត់ផ្គង់" />
          </el-col>
          <el-col :span="8">
            <app-date-picker
           
            size="small"
            label="កាលបរិច្ឆេទ"
            v-model="form.purchase_date"
            type="date" 
            ></app-date-picker>
          </el-col>
        </el-row>
        
       

        <el-form-item label="ទំនិញ">
          <el-select v-model="picked" value-key="id" filterable remote :remote-method="searchProducts"
            :disabled="!form.branch_id" placeholder="ស្វែងរកផលិតផល" style="width: 100%" @change="addLine">
            <el-option v-for="p in productOptions" :key="p.id" :label="p.name" :value="p" />
          </el-select>
        </el-form-item>
      </el-form>

      <el-table :data="form.items" size="small" border>
        <el-table-column prop="name" label="ផលិតផល" min-width="160" />
        <el-table-column label="ឯកតា" width="160">
          <template #default="{ row }">
            <el-select v-model="row.unit_id" size="small" @change="onUnitChange(row as Line)">
              <el-option v-for="u in row.units" :key="u.unit_id" :label="u.unit_name" :value="u.unit_id"
                :disabled="isUsed(row.product_id, u.unit_id, row as Line)" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="ចំនួន" width="160">
          <template #default="{ row }">
            <el-input-number v-model="row.qty" :min="0.01" :precision="2" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="តម្លៃទិញចូល" width="160" align="right">
          <template #default="{ row }">{{ row.cost_price == null ? "-" : money(row.cost_price) }}</template>
        </el-table-column>
        <el-table-column label="សរុប" width="140" align="right">
          <template #default="{ row }">{{ money((row.qty || 0) * (row.cost_price || 0)) }}</template>
        </el-table-column>
        <el-table-column width="80" align="center">
          <template #default="{ $index }">
            <app-button type="danger" @click="form.items.splice($index, 1)">លុប</app-button>
          </template>
        </el-table-column>
      </el-table>
      <h4 style="text-align: right">សរុប: {{ money(grandTotal) }}</h4>

      <template #footer>
        <app-button @click="dialogVisible = false">បោះបង់</app-button>
        <app-button type="primary" :loading="submitting" @click="submit">រក្សាទុក</app-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailVisible" title="ព័ត៌មានលម្អិត" width="70%">
      <template v-if="detail">
        <p>{{ detail.purchase_date }} | {{ detail.supplier_name }} | {{ detail.branch_name }}</p>
        <el-table :data="detail.items" size="small" border>
          <el-table-column prop="product_name" label="ផលិតផល" min-width="160" />
          <el-table-column prop="qty" label="ចំនួន" width="100" />
          <el-table-column prop="product_unit_name" label="ឯកតា" width="80" />
          <el-table-column label="តម្លៃដើម" width="140" align="right">
            <template #default="{ row }">{{ money(row.cost_price) }}</template>
          </el-table-column>
        </el-table>
        <h4 style="text-align: right">សរុប: {{ money(detail.total) }}</h4>
      </template>
    </el-dialog>
  </div>
</template>