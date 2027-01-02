<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRouter } from "vue-router";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppInput from "../components/AppInput.vue";
import AppSelect from "@/components/AppSelect.vue";
import { getPayment, getSale, addSalePayment, voidSale, getBranch } from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type { Payment } from "@/types/payment";
import type { SaleDetail, PayMethod, SaleStatus } from "@/types/sale";
import type { SelectOption } from "@/types/api.js";
import type { Branch } from "@/types/branch.js";
import { useAuthStore } from "@/stores/auth.js";
import { currencyLabel } from "@/composables/currency.js";
import { pricetypLabel } from "@/composables/pricetype";
import { methodLabel } from "@/composables/method";

const router = useRouter();
const auth = useAuthStore();

const columns = [
  { prop: "paid_at", label: "ពេលបង់ប្រាក់", minWidth: 160 },
  { prop: "invoice_no", label: "លេខវិក្កយបត្រ", minWidth: 190 },
  { prop: "customer_name", label: "អតិថិជន", slot: "customer", minWidth: 130 },
  { prop: "cashier_name", label: "អ្នកលក់", minWidth: 120 },
  { prop: "method", label: "វិធីសាស្ត្រ", slot: "method", width: 110, align: "center" },
  { prop: "amount", label: "ចំនួនបង់", slot: "amount", width: 130, align: "right" },
  { prop: "total", label: "សរុបវិក្កយបត្រ", slot: "total", width: 130, align: "right" },
  { prop: "paid_amount", label: "បានបង់សរុប", slot: "paid", width: 130, align: "right" },
  {  label: "លុយអាប់", slot: "change_amount", width: 130, align: "right" },
  { prop: "status", label: "ស្ថានភាព", slot: "status", width: 120, align: "center" },
  { prop: "branch_name", label: "សាខា", width: 120, align: "center" },
];

const statusMap: Record<SaleStatus, { label: string; type: "success" | "danger" | "info" }> = {
  completed: { label: "បានបញ្ចប់", type: "success" },
  pending: { label: "ជំពាក់", type: "danger" },
  void: { label: "បានលុប", type: "info" },
};
const money = (v: number, c: string) => `${Number(v ?? 0).toFixed(2)} ${c === "KHR" ? "រៀល" : "ដុល្លា"}`;

// The API returns the sale's id as `id`; prefer `sale_id` when it is filled in
const saleIdOf = (row: Payment) => row.sale_id || row.id;

const payments = ref<Payment[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const branches = ref<SelectOption[]>([]);

const filter = reactive({
  invoice_no: "",
  status: "",
  range: null as [string, string] | null,
  branch_id: null as number | null,
});

const fetchPayments = async () => {
  loading.value = true;
  try {
    const res = await getPayment({
      page: page.value,
      page_size: pageSize.value,
      invoice_no: filter.invoice_no.trim() || undefined,
      status: filter.status || undefined,
      date_from: filter.range?.[0],
      date_to: filter.range?.[1],
      branch_id: filter.branch_id,
    });
    payments.value = res.data.data ?? [];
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
  fetchPayments();
};

const onReset = () => {
  filter.invoice_no = "";
  filter.status = "";
  filter.range = null;
  filter.branch_id = null;
  onSearch();
};

/* ---------- add items to a pending sale ---------- */
const onAddItems = (row: Payment) => {
  router.push({ path: "/sales/new", query: { sale_id: saleIdOf(row) } });
};

/* ---------- detail dialog ---------- */
const detailVisible = ref(false);
const detail = ref<SaleDetail | null>(null);

const openDetail = async (row: Payment) => {
  try {
    const res = await getSale(saleIdOf(row));
    detail.value = res.data.data;
    detailVisible.value = true;
  } catch (e) {
    showError(e);
  }
};

/* ---------- add payment ---------- */
const payVisible = ref(false);
const paying = ref(false);
const payTargetId = ref<number | null>(null);
const payForm = reactive({ method: "cash" as PayMethod, amount: 0 });

const openPay = async (row: Payment) => {
  try {
    // Load the sale so the remaining balance is current
    const res = await getSale(saleIdOf(row));
    const sale: SaleDetail = res.data.data;
    payTargetId.value = saleIdOf(row);
    payForm.method = "cash";
    payForm.amount = Number((sale.total - sale.paid_amount).toFixed(2));
    payVisible.value = true;
  } catch (e) {
    showError(e);
  }
};

// const submitPay = async () => {
//   if (!payTargetId.value || payForm.amount <= 0) return;
//   paying.value = true;
//   try {
//     await addSalePayment(payTargetId.value, { method: payForm.method, amount: payForm.amount });
//     ElMessage.success("បានបង់ប្រាក់ដោយជោគជ័យ");
//     payVisible.value = false;
//     await fetchPayments();
//   } catch (e) {
//     showError(e);
//   } finally {
//     paying.value = false;
//   }
// };

/* ---------- void the whole invoice ---------- */
const onVoid = async (row: Payment) => {
  try {
    await ElMessageBox.confirm(
      `តើអ្នកចង់លុបវិក្កយបត្រ ${row.invoice_no} មែនទេ? ស្តុកនឹងត្រូវបានបង្វិលមកវិញ។`,
      "បញ្ជាក់",
      { type: "warning", confirmButtonText: "លុប", cancelButtonText: "បោះបង់" }
    );
  } catch {
    return; // cancelled
  }
  try {
    await voidSale(saleIdOf(row));
    ElMessage.success("បានលុបដោយជោគជ័យ");
    await fetchPayments();
  } catch (e) {
    showError(e);
  }
};

onMounted(() => {
  fetchPayments();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ការបង់ប្រាក់</span>
    </div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-input v-model="filter.invoice_no" placeholder="លេខវិក្កយបត្រ" clearable @enter="onSearch" />
        <el-form-item>
          <el-select size="small" v-model="filter.status" placeholder="ស្ថានភាព" clearable style="width: 150px">
            <el-option v-for="(v, k) in statusMap" :key="k" :label="v.label" :value="k" />
          </el-select>
        </el-form-item>
        <app-select v-model="filter.branch_id" :options="branches" placeholder="សាខា" />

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
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <app-table
        :data="payments"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchPayments"
        actions-width="240"
      >
        <template #customer="{ row }">{{ row.customer_name || "-" }}</template>
        <template #method="{ row }">{{ methodLabel(row.method) }}</template>
        <template #amount="{ row }">{{ money(row.amount, row.payment_currency) }}</template>
        <template #total="{ row }">{{ money(row.total, row.currency) }}</template>
        <template #paid="{ row }">{{ money(row.paid_amount, row.currency) }}</template>
        <template #change_amount="{row}">{{ money(row.change_amount, row.currency) }}</template>
        <template #status="{ row }">
          <el-tag :type="statusMap[row.status as SaleStatus]?.type" size="small">
            {{ statusMap[row.status as SaleStatus]?.label }}
          </el-tag>
        </template>

        <template #actions="{ row }">
          <app-button style="background-color: forestgreen; color: azure;" icon="View" @click="openDetail(row as Payment)">មើល</app-button>
          <app-button v-if="row.status === 'pending'" icon="Plus" @click="onAddItems(row as Payment)">
            បន្ថែមទំនិញ
          </app-button>
          <app-button v-if="row.status === 'pending'" type="primary" icon="Money" @click="openPay(row as Payment)">
            បង់ប្រាក់
          </app-button>
          <app-button v-if="row.status !== 'void'" type="danger" icon="Delete" @click="onVoid(row as Payment)">
            លុប
          </app-button>
        </template>
      </app-table>
    </div>

    <!-- Detail -->
    <el-dialog v-model="detailVisible" title="ព័ត៌មានលម្អិតវិក្កយបត្រ" width="80%">
      <template v-if="detail">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="លេខវិក្កយបត្រ">{{ detail.invoice_no }}</el-descriptions-item>
          <el-descriptions-item label="កាលបរិច្ឆេទ">{{ detail.sale_date }}</el-descriptions-item>
          <el-descriptions-item label="អតិថិជន">{{ detail.customer_name || "-" }}</el-descriptions-item>
          <el-descriptions-item label="អ្នកលក់">{{ detail.cashier_name }}</el-descriptions-item>
          <el-descriptions-item label="សរុបរង">{{ money(detail.subtotal, detail.currency) }}</el-descriptions-item>
          <el-descriptions-item label="បញ្ចុះតម្លៃ">{{ money(detail.discount, detail.currency) }}</el-descriptions-item>
          <el-descriptions-item label="ពន្ធ">{{ money(detail.tax, detail.currency) }}</el-descriptions-item>
          <el-descriptions-item label="សរុប">{{ money(detail.total, detail.currency) }}</el-descriptions-item>
          <el-descriptions-item label="បានបង់">{{ money(detail.paid_amount, detail.currency) }}</el-descriptions-item>
          <el-descriptions-item label="អាប់">{{ money(detail.change_amount, detail.currency) }}</el-descriptions-item>
        </el-descriptions>

        <h4 style="margin: 16px 0 8px">ទំនិញ</h4>
        <el-table :data="detail.items" size="small" border>
          <el-table-column prop="product_name" label="ផលិតផល" min-width="160" />
          <el-table-column label="ចំនួន" width="80" align="center">
            <template #default="{ row }">{{ row.qty }} {{ row.product_unit_name }}</template>
          </el-table-column>
          <el-table-column label="ប្រភេទ" width="80" align="center">
            <template #default="{ row }">{{ pricetypLabel(row.price_type) }}</template>
          </el-table-column>
          <el-table-column label="តម្លៃ" width="150" align="right">
            <template #default="{ row }">{{ row.unit_price.toFixed(2) }} {{ currencyLabel(auth.currencySymbol) }}</template>
          </el-table-column>
          <el-table-column label="បញ្ចុះ" width="150" align="right">
            <template #default="{ row }">{{ row.discount.toFixed(2) }} {{ currencyLabel(auth.currencySymbol) }}</template>
          </el-table-column>
          <el-table-column label="សរុប" width="150" align="right">
            <template #default="{ row }">{{ row.line_total.toFixed(2) }} {{ currencyLabel(auth.currencySymbol) }}</template>
          </el-table-column>
        </el-table>

        <h4 style="margin: 16px 0 8px">ការបង់ប្រាក់</h4>
        <el-table :data="detail.payments" size="small" border>
          <el-table-column prop="paid_at" label="ពេលវេលា" min-width="160" />
          <el-table-column label="វិធីសាស្ត្រ" width="110">
            <template #default="{ row }">{{ methodLabel(row.method) }}</template>
          </el-table-column>
          <el-table-column label="ចំនួន" width="120" align="right">
            <template #default="{ row }">{{ row.amount.toFixed(2) }} {{ currencyLabel(auth.currencySymbol) }}</template>
          </el-table-column>
        </el-table>
      </template>
    </el-dialog>

    <!-- Pay remaining -->
    <!-- <el-dialog v-model="payVisible" title="បង់ប្រាក់បន្ថែម" width="420px">
      <el-form label-position="top" @submit.prevent>
        <el-form-item label="វិធីសាស្ត្រ">
          <el-radio-group v-model="payForm.method">
            <el-radio-button value="cash">សាច់ប្រាក់</el-radio-button>
            <el-radio-button value="bank">ធនាគារ</el-radio-button>
            <el-radio-button value="card">កាត</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="ចំនួន">
          <el-input-number v-model="payForm.amount" :min="0.01" :precision="2" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <app-button @click="payVisible = false">បោះបង់</app-button>
        <app-button type="primary" :loading="paying" @click="submitPay">បញ្ជាក់</app-button>
      </template>
    </el-dialog> -->
  </div>
</template>