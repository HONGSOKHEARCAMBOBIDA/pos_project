<script setup lang="ts">
import { onMounted, ref } from "vue";
import SaleDayCard from "@/components/SaleDayCard.vue";
import AppSelect from "@/components/AppSelect.vue";
import AppButton from "@/components/AppButton.vue";
import { getSaleMonthly } from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type { SelectOption } from "@/types/api";
import { useBranch } from "@/composables/useBranch";
import type { SaleDialyReport } from "@/types/sale";
const months = ["មករា", "កុម្ភៈ", "មីនា", "មេសា", "ឧសភា", "មិថុនា",
  "កក្កដា", "សីហា", "កញ្ញា", "តុលា", "វិច្ឆិកា", "ធ្នូ"];
const monthLabel = (d: string) => {
  const [y, m] = d.split("-");
  return `ខែ${months[Number(m) - 1]} ${y}`;
};
const weekdays = ["ថ្ងៃអាទិត្យ", "ថ្ងៃច័ន្ទ", "ថ្ងៃអង្គារ", "ថ្ងៃពុធ", "ថ្ងៃព្រហស្បតិ៍", "ថ្ងៃសុក្រ", "ថ្ងៃសៅរ៍"];
const weekday = (d: string) => weekdays[new Date(`${d}`).getDay()];
const lastDay = (v: string) => {
  const [y, m] = v.split("-").map(Number);
  return `${v}-${new Date(y, m, 0).getDate()}`;
};
const branchId = ref<number | null>(null);
const range = ref<[string, string] | null>(null);
const rows = ref<SaleDialyReport[]>([]);
const page = ref(1);
const pageSize = 12;
const total = ref(0);
const loading = ref(false);

const {
  branches,
  branchloading,
  fetchBranch,
} = useBranch();


const fetchDaily = async () => {
  loading.value = true;
  try {
    const res = await getSaleMonthly({
      page: page.value,
      page_size: pageSize,
      date_from: range.value ? `${range.value[0]}-01` : undefined,
      date_to: range.value ? lastDay(range.value[1]) : undefined,
      branch_id: branchId.value || undefined,
    });
    rows.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};


const onSearch = () => {
  page.value = 1;
  fetchDaily();
};

const onReset = () => {
  branchId.value = null;
  range.value = null;
  onSearch();
};

onMounted(() => {
  fetchDaily();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title"><span>របាយការណ៍លក់ប្រចាំខែ</span></div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-select v-model="branchId" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <el-date-picker v-model="range" type="monthrange" size="small" value-format="YYYY-MM-DD"
            start-placeholder="ពីខែ" end-placeholder="ដល់ខែ" />
        </el-form-item>
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <div v-loading="loading">
        <el-empty v-if="!rows.length" description="គ្មានទិន្នន័យ" />
        <div v-else class="grid">
          <div v-for="r in rows" :key="`${r.sale_date}-${r.branch_id}-${r.currency}`">
            <h4>{{ monthLabel(r.sale_date) }}</h4>
            <SaleDayCard :data="r" />
          </div>
        </div>
      </div>

      <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @current-change="fetchDaily" />
    </div>
  </div>
</template>

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 16px;
}
.grid h4 { margin: 0 0 6px; text-align: center; }
</style>