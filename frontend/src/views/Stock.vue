<script setup lang="ts">
import { ref, reactive, watch, onMounted } from "vue";
import { ElMessage } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppSelect from "@/components/AppSelect.vue";
import { getStockMovements, adjustStock, getProduct, getBranch } from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type { StockMovement } from "@/types/purchase";
import type { Product } from "@/types/product";
import type { Branch } from "@/types/branch.js";
import type { SelectOption } from "@/types/api.js";

const columns = [
  { prop: "created_at", label: "កាលបរិច្ឆេទ", minWidth: 160 },
  { prop: "product_name", label: "ផលិតផល", minWidth: 160 },
   { prop: "qty", label: "ចំនួន", width: 100, align: "right" },
   { prop: "product_unit_name", label: "ឯកតា", minWidth: 160 },
  { prop: "type", label: "ស្ថានភាព", slot: "type", width: 110, align: "center" },
 
  { prop: "reference_type", label: "ប្រភព", slot: "reference", minWidth: 150 },
];

const typeMap = {
  in: { label: "ចូល", type: "success" },
  out: { label: "ចេញ", type: "danger" },
  adjust: { label: "កែតម្រូវ", type: "warning" },
} as const;

const referenceMap: Record<string, string> = {
  sale: "ការលក់",
  sale_void: "លុបការលក់",
  purchase: "ការទិញចូល",
  purchase_void: "លុបការទិញ",
  adjustment: "រាប់ស្តុក",
};

const movements = ref<StockMovement[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const type = ref("");
const branch_id = ref<number | null>(null);
const branches = ref<SelectOption[]>([]);

const fetchMovements = async () => {
  loading.value = true;
  try {
    const res = await getStockMovements({
      page: page.value,
      page_size: pageSize.value,
      type: type.value || undefined,
      branch_id: branch_id.value,
    });
    movements.value = res.data.data ?? [];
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
  fetchMovements();
};

const onReset = () => {
  type.value = "";
  branch_id.value = null;
  onSearch();
};

/* ---------- adjust ---------- */
const dialogVisible = ref(false);
const submitting = ref(false);
const productOptions = ref<Product[]>([]);
const form = reactive({
  branch_id: null as number | null,
  product: null as Product | null,
  counted_qty: 0,
});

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

watch(() => form.branch_id, () => {
  form.product = null;
  productOptions.value = [];
  searchProducts("");
});

const openAdjust = () => {
  Object.assign(form, { branch_id: null, product: null, counted_qty: 0 });
  dialogVisible.value = true;
};

const submit = async () => {
  if (!form.branch_id || !form.product) return ElMessage.warning("សូមជ្រើសរើសសាខា និងផលិតផល");
  submitting.value = true;
  try {
    await adjustStock(
      { product_id: form.product.id, counted_qty: form.counted_qty ?? 0 },
      form.branch_id,
    );
    ElMessage.success("បានកែតម្រូវដោយជោគជ័យ");
    dialogVisible.value = false;
    await fetchMovements();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchMovements();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ចលនាស្តុក</span>
      <!-- <app-button icon="Edit" @click="openAdjust">កែតម្រូវស្តុក</app-button> -->
    </div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <el-form-item>
          <el-select v-model="type" size="small" placeholder="ប្រភេទ" clearable style="width: 150px">
            <el-option v-for="(v, k) in typeMap" :key="k" :label="v.label" :value="k" />
          </el-select>
        </el-form-item>
        <app-select v-model="branch_id" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <app-table
        :data="movements"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchMovements"
      >
        <template #type="{ row }">
          <el-tag :type="typeMap[row.type as StockMovement['type']].type" size="small">
            {{ typeMap[row.type as StockMovement['type']].label }} {{ row.base_qty }} {{ row.product_base_unit_name }}
          </el-tag>
        </template>
        <template #reference="{ row }">
          {{ referenceMap[row.reference_type] ?? "-" }} {{ row.base_qty }} {{ row.product_base_unit_name }}
          <span v-if="row.reference_id">#{{ row.reference_id }}</span>
        </template>
      </app-table>
    </div>

    <el-dialog v-model="dialogVisible" title="កែតម្រូវស្តុក" width="420px">
      <el-form label-position="top" @submit.prevent>
        <app-select v-model="form.branch_id" label="សាខា" :options="branches" placeholder="ជ្រើសរើសសាខា" />
        <el-form-item label="ផលិតផល">
          <el-select
            v-model="form.product"
            value-key="id"
            filterable
            remote
            :remote-method="searchProducts"
            :disabled="!form.branch_id"
            placeholder="ស្វែងរកផលិតផល"
            style="width: 100%"
          >
            <el-option v-for="p in productOptions" :key="p.id" :label="p.name" :value="p" />
          </el-select>
        </el-form-item>
        <p v-if="form.product">ស្តុកក្នុងប្រព័ន្ធ: {{ form.product.stock_qty }} </p>
        <el-form-item label="ចំនួនរាប់ជាក់ស្តែង">
          <el-input-number v-model="form.counted_qty" :min="0" :precision="2" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <app-button @click="dialogVisible = false">បោះបង់</app-button>
        <app-button type="primary" :loading="submitting" @click="submit">រក្សាទុក</app-button>
      </template>
    </el-dialog>
  </div>
</template>