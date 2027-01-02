<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import AppSelect from "@/components/AppSelect.vue";
import AppButton from "@/components/AppButton.vue";
import { showError } from "@/composables/useErrorHandler";
import { useBranch } from "@/composables/useBranch";
import type { TopSaleFilter } from "@/types/sale";
import { useAuthStore } from "@/stores/auth";
import { currencyLabel } from "@/composables/currency";
interface TopRow {
  name: string;
  branch: string;
  value: number;
  product_unit_name?: string
}

const props = defineProps<{
  title: string;
  load: (params: TopSaleFilter) => Promise<TopRow[]>;
  money?: boolean;
  desc?: boolean
}>();


const auth = useAuthStore();
const branchId = ref<number | null>(null);
const range = ref<[string, string] | null>(null);
const rows = ref<TopRow[]>([]);
const loading = ref(false);

const { branches, fetchBranch } = useBranch();

const max = computed(() => Math.max(0, ...rows.value.map((r) => r.value)));
const percent = (v: number) => (max.value > 0 && v > 0 ? (v / max.value) * 100 : 0);

const fetchReport = async () => {
  loading.value = true;
  try {
    rows.value = await props.load({
      date_from: range.value?.[0],
      date_to: range.value?.[1],
      branch_id: branchId.value || undefined,
    });
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const onReset = () => {
  branchId.value = null;
  range.value = null;
  fetchReport();
};

onMounted(() => {
  fetchReport();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title"><span>{{ title }}</span></div>

    <div class="panel__body">
      <el-form inline @submit.prevent>
        <app-select v-model="branchId" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <el-date-picker v-model="range" type="daterange" size="small" value-format="YYYY-MM-DD"
            start-placeholder="ចាប់ពី" end-placeholder="ដល់" />
        </el-form-item>
        <el-form-item>
          <app-button type="primary" icon="Search" :disabled="loading" @click="fetchReport">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" :disabled="loading" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <div v-loading="loading" class="list">
        <el-empty v-if="!loading && !rows.length" description="គ្មានទិន្នន័យ" />
        <div v-for="(r, i) in rows" :key="`${r.name}-${r.branch}-${i}`" class="row">
          <div class="head">
            <span>{{ i + 1 }}. {{ r.name }} <small>{{ r.branch }}</small></span>
            <strong :class="{ loss: r.value < 0 }">{{ r.value }}
              {{ props.money === true ? `${currencyLabel(auth.currencySymbol)}` : r.product_unit_name }}</strong>
          </div>
          <el-progress striped-flow :percentage="percent(r.value)" :show-text="false" :stroke-width="15" :status="i === 0 && r.value > 0
            ? (desc ? 'exception' : 'success')
            : 'warning'" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.list {
  min-height: 200px;
  max-width: 800px;
}

.row {
  margin-bottom: 16px;
}

.head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 4px;
}

.head small {
  margin-left: 6px;
  color: var(--el-text-color-secondary);
}

.loss {
  color: var(--el-color-danger);
}
</style>