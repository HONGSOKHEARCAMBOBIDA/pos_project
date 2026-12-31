<script setup lang="ts">
import { SaleDialyReport } from "@/types/sale";
import { computed } from "vue";

export interface DayTotal extends SaleDialyReport {}

const props = defineProps<{ data: DayTotal }>();

const money = (v: number) => {
  const n = v.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
  return props.data.currency === "KHR" ? `${n} ៛` : `$${n}`;
};

const rows = computed(() => {
  const d = props.data;
  return [
    { label: "វិក្កយបត្រសរុប", value: String(d.total_invoice) },
    { label: "សាខា", value: d.branch_name },
    { label: "សរុប", value: money(d.subtotal) },
    { label: "បញ្ចុះតម្លៃ", value: money(d.discount) },
    { label: "សរុបសុទ្ធ", value: money(d.subtotal - d.discount) },
    { label: "ពន្ធ", value: money(d.tax) },
    { label: "តម្លៃសរុប", value: money(d.total) },
    { label: "បង់ប្រាក់រួច", value: money(d.total - d.due_amount) },
    { label: "នៅសល់", value: money(d.due_amount) },
    { label: "ចំនេញសុទ្ធ", value: money(d.gross_profit) },
  ];
});
</script>

<template>
  <table class="day-card">
    <tbody>
      <tr v-for="r in rows" :key="r.label">
        <th scope="row">{{ r.label }}</th>
        <td>{{ r.value }}</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.day-card {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.day-card th,
.day-card td {
  border: 1px solid var(--el-border-color);
  padding: 5px 6px;
}
.day-card th {
  text-align: left;
  font-weight: 600;
}
.day-card td {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.day-card tr:nth-child(odd) {
  background: var(--el-fill-color-light);
}
</style>
