<script setup lang="ts">
import { ref, reactive, onMounted, computed } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRouter } from "vue-router";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppInput from "../components/AppInput.vue";
import {
  getSalesPending,
  getSale,
  addSalePayment,
  voidSale,
  getBranch,
  getExchangeRate,
} from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type {
  SaleList,
  SaleDetail,
  PayMethod,
  SaleStatus,
  PaymentCreate,
  Currency,
} from "@/types/sale";
import { SelectOption } from "@/types/api.js";
import { Branch } from "@/types/branch.js";
import AppSelect from "@/components/AppSelect.vue";
import { useAuthStore } from "@/stores/auth.js";
import { currencyLabel } from "@/composables/currency.js";
import { pricetypLabel } from "@/composables/pricetype";
import { methodLabel } from "@/composables/method";
const router = useRouter();
const auth = useAuthStore();
const columns = [
  { prop: "invoice_no", label: "លេខវិក្កយបត្រ", minWidth: 190 },
  { prop: "sale_date", label: "កាលបរិច្ឆេទ", minWidth: 160 },
  { prop: "customer_name", label: "អតិថិជន", slot: "customer", minWidth: 130 },
  { prop: "cashier_name", label: "អ្នកលក់", minWidth: 120 },
  { prop: "total", label: "សរុប", slot: "total", width: 120, align: "right" },
  {
    prop: "paid_amount",
    label: "បានបង់",
    slot: "paid",
    width: 120,
    align: "right",
  },
  {
    prop: "status",
    label: "ស្ថានភាព",
    slot: "status",
    width: 120,
    align: "center",
  },
  { prop: "branch_name", label: "សាខា", width: 120, align: "center" },
];

const statusMap: Record<
  SaleStatus,
  { label: string; type: "success" | "danger" | "info" }
> = {
  completed: { label: "បានបញ្ចប់", type: "success" },
  pending: { label: "ជំពាក់", type: "danger" },
  void: { label: "បានលុប", type: "info" },
};
const money = (v: number, c: string) =>
  `${Number(v).toFixed(2)} ${c === "KHR" ? "រៀល" : "ដុល្លា"}`;

const sales = ref<SaleList[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const branches = ref<SelectOption[]>([]);

const filter = reactive({
  invoice_no: "",
  status: "" as string,
  range: null as [string, string] | null,
  branch_id: null,
});

const fetchSales = async () => {
  loading.value = true;
  try {
    const res = await getSalesPending({
      page: page.value,
      page_size: pageSize.value,
      invoice_no: filter.invoice_no.trim() || undefined,
      date_from: filter.range?.[0],
      date_to: filter.range?.[1],
      branch_id: filter.branch_id,
    });
    sales.value = res.data.data ?? [];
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
    branches.value = (res.data.data ?? []).map((r: Branch) => ({
      label: r.name,
      value: r.id,
    }));
  } catch (e) {
    showError(e);
  }
};

const onSearch = () => {
  page.value = 1;
  fetchSales();
};
const onReset = () => {
  filter.invoice_no = "";
  filter.status = "";
  filter.range = null;
  filter.branch_id = null;
  onSearch();
};

/* ---------- add items to a pending sale ---------- */
const onAddItems = (row: SaleList) => {
  router.push({ path: "/sales/new", query: { sale_id: row.id } });
};

/* ---------- detail dialog ---------- */
const detailVisible = ref(false);
const detail = ref<SaleDetail | null>(null);

const loadDetail = async (id: number) => {
  const res = await getSale(id);
  detail.value = res.data.data;
};

const openDetail = async (row: SaleList) => {
  try {
    await loadDetail(row.id);
    detailVisible.value = true;
  } catch (e) {
    showError(e);
  }
};

/* ---------- add payment ---------- */
const payVisible = ref(false);
const paying = ref(false);
const payTarget = ref<SaleList | null>(null);
const payForm = reactive<PaymentCreate>({
  method: "cash" as PayMethod,
  amount: 0,
  currency: `${auth.currencySymbol}` as Currency,
});
const saleCurrency = computed(() => auth.currencySymbol as Currency);
const rate = ref(0);
const loadRate = async () => {
  try {
    const res = await getExchangeRate();
    rate.value = Number(res.data.data.usd_to_khr); // match your API field
  } catch (e) {
    showError(e);
  }
};
const round2 = (n: number) => Math.round((n + Number.EPSILON) * 100) / 100;
const toSale = (amount: number, cur: Currency) => {
  if (cur === saleCurrency.value) return amount;
  if (!rate.value) return 0;
  return round2(cur === "KHR" ? amount / rate.value : amount * rate.value);
};
const fromSale = (amount: number, cur: Currency) => {
  if (cur === saleCurrency.value) return round2(amount);
  if (!rate.value) return 0;
  return cur === "KHR"
    ? Math.ceil(round2(amount * rate.value)) // riel has no cents
    : Math.ceil((amount / rate.value) * 100 - 1e-9) / 100;
};

const onCurrencyChange = (p: PaymentCreate) => {
  if (!rate.value) return;
  const old: Currency = p.currency === "USD" ? "KHR" : "USD";
  p.amount = fromSale(toSale(p.amount || 0, old), p.currency);
};

const openPay = (row: SaleList) => {
  payTarget.value = row;
  payForm.method = "cash";
  payForm.amount = Number((row.total - row.paid_amount).toFixed(2));
  payVisible.value = true;
  payForm.currency = row.currency as Currency;
};

const submitPay = async () => {
  if (!payTarget.value || payForm.amount <= 0) return;
  paying.value = true;
  try {
    await addSalePayment(payTarget.value.id, {
      method: payForm.method,
      amount: payForm.amount,
      currency: payForm.currency,
    });
    ElMessage.success("បានបង់ប្រាក់ដោយជោគជ័យ");
    payVisible.value = false;
    await fetchSales();
  } catch (e) {
    showError(e);
  } finally {
    paying.value = false;
  }
};

/* ---------- void ---------- */
const onVoid = async (row: SaleList) => {
  try {
    await ElMessageBox.confirm(
      `តើអ្នកចង់លុបវិក្កយបត្រ ${row.invoice_no} មែនទេ? ស្តុកនឹងត្រូវបានបង្វិលមកវិញ។`,
      "បញ្ជាក់",
      { type: "warning", confirmButtonText: "លុប", cancelButtonText: "បោះបង់" },
    );
  } catch {
    return; // cancelled
  }
  try {
    await voidSale(row.id);
    ElMessage.success("បានលុបដោយជោគជ័យ");
    await fetchSales();
  } catch (e) {
    showError(e);
  }
};

onMounted(() => {
  loadRate();
  fetchSales();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ការលក់</span>
      <app-button
        style="background-color: yellow"
        icon="Plus"
        @click="router.push('/sales/new')"
        >លក់ថ្មី</app-button
      >
    </div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-input
          v-model="filter.invoice_no"
          placeholder="លេខវិក្កយបត្រ"
          clearable
          @enter="onSearch"
        />
        <app-select
          v-model="filter.branch_id"
          :options="branches"
          placeholder="សាខា"
        ></app-select>

        <el-form-item>
          <el-date-picker
            size="small"
            v-model="filter.range"
            type="daterange"
            value-format="YYYY-MM-DD"
            start-placeholder="ចាប់ពី"
            end-placeholder="ដល់"
          />
        </el-form-item>
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch"
            >ស្វែងរក</app-button
          >
          <app-button icon="RefreshLeft" @click="onReset"
            >កំណត់ឡើងវិញ</app-button
          >
        </el-form-item>
      </el-form>

      <app-table
        :data="sales"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchSales"
        actions-width="340"
      >
        <template #customer="{ row }">{{ row.customer_name || "-" }}</template>
        <template #total="{ row }">{{
          money(row.total, row.currency)
        }}</template>
        <template #paid="{ row }">{{
          money(row.paid_amount, row.currency)
        }}</template>
        <template #status="{ row }">
          <el-tag :type="statusMap[row.status as SaleStatus].type" size="small">
            {{ statusMap[row.status as SaleStatus].label }}
          </el-tag>
        </template>

        <template #actions="{ row }">
          <app-button
            style="background-color: forestgreen; color: azure"
            icon="View"
            @click="openDetail(row as SaleList)"
            >មើល</app-button
          >
          <app-button
            v-if="row.status === 'pending'"
            icon="Plus"
            @click="onAddItems(row as SaleList)"
          >
            បន្ថែមទំនិញ
          </app-button>
          <app-button
            v-if="row.status === 'pending'"
            type="primary"
            icon="Money"
            @click="openPay(row as SaleList)"
          >
            បង់ប្រាក់
          </app-button>
          <app-button
            v-if="row.status !== 'void'"
            type="danger"
            icon="Delete"
            @click="onVoid(row as SaleList)"
          >
            លុប
          </app-button>
        </template>
      </app-table>
    </div>

    <!-- Detail -->
    <el-dialog
      v-model="detailVisible"
      title="ព័ត៌មានលម្អិតវិក្កយបត្រ"
      width="80%"
    >
      <template v-if="detail">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="លេខវិក្កយបត្រ">{{
            detail.invoice_no
          }}</el-descriptions-item>
          <el-descriptions-item label="កាលបរិច្ឆេទ">{{
            detail.sale_date
          }}</el-descriptions-item>
          <el-descriptions-item label="អតិថិជន">{{
            detail.customer_name || "-"
          }}</el-descriptions-item>
          <el-descriptions-item label="អ្នកលក់">{{
            detail.cashier_name
          }}</el-descriptions-item>
          <el-descriptions-item label="សរុបរង">{{
            money(detail.subtotal, detail.currency)
          }}</el-descriptions-item>
          <el-descriptions-item label="បញ្ចុះតម្លៃ">{{
            money(detail.discount, detail.currency)
          }}</el-descriptions-item>
          <el-descriptions-item label="ពន្ធ">{{
            money(detail.tax, detail.currency)
          }}</el-descriptions-item>
          <el-descriptions-item label="សរុប">{{
            money(detail.total, detail.currency)
          }}</el-descriptions-item>
          <el-descriptions-item label="បានបង់">{{
            money(detail.paid_amount, detail.currency)
          }}</el-descriptions-item>
          <el-descriptions-item label="អាប់">{{
            money(detail.change_amount, detail.currency)
          }}</el-descriptions-item>
        </el-descriptions>

        <h4 style="margin: 16px 0 8px">ទំនិញ</h4>
        <el-table :data="detail.items" size="small" border>
          <el-table-column prop="product_name" label="ផលិតផល" min-width="160" />
          <el-table-column slot="qty" label="ចំនួន" width="80" align="center">
            <template #default="{ row }">
              {{ row.qty }} {{ row.product_unit_name }}
            </template>
          </el-table-column>
          <el-table-column
            slot="price_type"
            label="ប្រភេទ"
            width="80"
            align="center"
          >
            <template #default="{ row }">
              {{ pricetypLabel(row.price_type) }}
            </template>
          </el-table-column>
          <el-table-column label="តម្លៃ" width="150" align="right">
            <template #default="{ row }"
              >{{ row.unit_price.toFixed(2) }}
              {{ currencyLabel(auth.currencySymbol) }}</template
            >
          </el-table-column>
          <el-table-column label="បញ្ចុះ" width="150" align="right">
            <template #default="{ row }"
              >{{ row.discount.toFixed(2) }}
              {{ currencyLabel(auth.currencySymbol) }}</template
            >
          </el-table-column>
          <el-table-column label="សរុប" width="150" align="right">
            <template #default="{ row }"
              >{{ row.line_total.toFixed(2) }}
              {{ currencyLabel(auth.currencySymbol) }}</template
            >
          </el-table-column>
        </el-table>

        <h4 style="margin: 16px 0 8px">ការបង់ប្រាក់</h4>
        <el-table :data="detail.payments" size="small" border>
          <el-table-column prop="paid_at" label="ពេលវេលា" min-width="160" />
          <el-table-column slot="method" label="វិធីសាស្ត្រ" width="110">
            <template #default="{ row }">
              {{ methodLabel(row.method) }}
            </template>
          </el-table-column>
          <el-table-column label="ចំនួន" width="120" align="right">
            <template #default="{ row }"
              >{{ row.amount.toFixed(2) }}
              {{ currencyLabel(auth.currencySymbol) }}</template
            >
          </el-table-column>
        </el-table>
      </template>
    </el-dialog>

    <!-- Pay remaining -->
    <el-dialog v-model="payVisible" title="បង់ប្រាក់បន្ថែម" width="420px">
      <el-form label-position="top" @submit.prevent>
        <el-form-item label="វិធីសាស្ត្រ">
          <el-radio-group v-model="payForm.method">
            <el-radio-button value="cash">សាច់ប្រាក់</el-radio-button>
            <el-radio-button value="bank">ធនាគារ</el-radio-button>
            <el-radio-button value="card">កាត</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item>
          <el-select
            v-model="payForm.currency"
            @change="onCurrencyChange(payForm)"
          >
            <el-option value="KHR" label="រៀល" />
            <el-option value="USD" label="ដុល្លា" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-input-number
            v-model="payForm.amount"
            :min="0.01"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <app-button @click="payVisible = false">បោះបង់</app-button>
        <app-button type="primary" :loading="paying" @click="submitPay"
          >បញ្ជាក់</app-button
        >
      </template>
    </el-dialog>
  </div>
</template>
