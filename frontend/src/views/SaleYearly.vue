<script setup lang="ts">
import { onMounted, ref } from "vue";
import SaleDayCard from "@/components/SaleDayCard.vue";
import AppSelect from "@/components/AppSelect.vue";
import AppButton from "@/components/AppButton.vue";
import { getSaleYearly } from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import { useBranch } from "@/composables/useBranch";
import type { SaleDialyReport } from "@/types/sale";

const yearLabel = (d: string) => `ឆ្នាំ ${String(d).slice(0, 4)}`;

const branchId = ref<number | null>(null);
const range = ref<[string, string] | null>(null);
const rows = ref<SaleDialyReport[]>([]);
const page = ref(1);
const pageSize = 12;
const total = ref(0);
const loading = ref(false);

const { branches, fetchBranch } = useBranch();

const fetchYearly = async () => {
  loading.value = true;
  try {
    const res = await getSaleYearly({
      page: page.value,
      page_size: pageSize,
      date_from: range.value ? `${range.value[0]}-01-01` : undefined,
      date_to: range.value ? `${range.value[1]}-12-31` : undefined,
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
  fetchYearly();
};

const onReset = () => {
  branchId.value = null;
  range.value = null;
  onSearch();
};

onMounted(() => {
  fetchYearly();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title"><span>របាយការណ៍លក់ប្រចាំឆ្នាំ</span></div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-select v-model="branchId" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <el-date-picker v-model="range" type="yearrange" size="small" value-format="YYYY"
            start-placeholder="ពីឆ្នាំ" end-placeholder="ដល់ឆ្នាំ" />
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
            <h4>{{ yearLabel(r.sale_date) }}</h4>
            <SaleDayCard :data="r" />
          </div>
        </div>
      </div>

      <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total"
        layout="total, prev, pager, next" @current-change="fetchYearly" />
    </div>
  </div>
</template>