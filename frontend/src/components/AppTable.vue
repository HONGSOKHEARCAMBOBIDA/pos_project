<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { TableColumnCtx } from "element-plus";

interface RowData {
  [key: string]: any;
}

interface Column extends Partial<TableColumnCtx<RowData>> {
  prop?: string;
  label?: string;
  slot?: string;
}

interface Props {
  data?: RowData[];
  columns: Column[];
  loading?: boolean;
  showIndex?: boolean;
  indexLabel?: string;
  actionsLabel?: string;
  actionsWidth?: string | number;
  showPagination?: boolean;
  currentPage?: number;
  pageSize?: number;
  total?: number;
  tableProps?: Record<string, any>;
  selectable?: boolean;
  expandable?: boolean;
  headerColor?: string;
  headerTextColor?: string;
  height?: number;
}

const props = withDefaults(defineProps<Props>(), {
  data: () => [],
  loading: false,
  showIndex: false,
  indexLabel: "ល.រ",
  actionsLabel: "សកម្មភាព",
  actionsWidth: 190,
  showPagination: true,
  currentPage: 1,
  pageSize: 10,
  total: 0,
  tableProps: () => ({}),
  selectable: false,
  expandable: false,
  headerColor: "#F1F5F9",
  headerTextColor: "#334155",
});

const emit = defineEmits<{
  "update:currentPage": [value: number];
  "update:pageSize": [value: number];
  "page-change": [];
  "selection-change": [rows: RowData[]];
}>();

const currentPageProxy = computed({
  get: () => props.currentPage,
  set: (value) => emit("update:currentPage", value),
});

const pageSizeProxy = computed({
  get: () => props.pageSize,
  set: (value) => emit("update:pageSize", value),
});

const onSelectionChange = (rows: RowData[]) => {
  emit("selection-change", rows);
};

// ជម្រះការជ្រើសរើស ពេលទិន្នន័យប្តូរ
watch(
  () => props.data,
  () => emit("selection-change", []),
);
</script>

<template>
  <div class="app-table">
    <div v-if="showPagination" class="app-table-pagination">
      <span>សរុប {{ total }}</span>

      <el-pagination
        v-model:current-page="currentPageProxy"
        v-model:page-size="pageSizeProxy"
        :total="total"
        layout="prev, pager, next"
        @change="emit('page-change')"
      />
    </div>

    <el-table
      :data="data"
      v-loading="loading"
      stripe
      border
      v-bind="tableProps"
      :height="height"
      size="small"
      @selection-change="onSelectionChange"
      :header-cell-style="{
        background: headerColor,
        color: headerTextColor,
        fontWeight: 'bold',
      }"
    >
      <el-table-column v-if="selectable" type="selection" width="50" />

      <el-table-column
        v-if="showIndex"
        :resizable="false"
        type="index"
        :label="indexLabel"
        width="50"
        align="center"
      />

      <el-table-column v-if="expandable" type="expand">
        <template #default="scope">
          <slot name="expand" v-bind="scope" />
        </template>
      </el-table-column>

      <el-table-column
        v-for="col in columns"
        :key="col.prop || col.label"
        v-bind="col"
      >
        <template v-if="col.slot" #default="scope">
          <slot :name="col.slot" v-bind="scope" />
        </template>
      </el-table-column>

      <el-table-column
        v-if="$slots.actions"
        align="center"
        :label="actionsLabel"
        :width="actionsWidth"
      >
        <template #default="scope">
          <slot name="actions" v-bind="scope" />
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<style scoped>
.app-table-pagination {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 12px;
  margin-bottom: 6px;
}
</style>