<script setup lang="ts">
import TopSaleList from "@/components/TopSaleList.vue";
import { getTopsaleproduct } from "@/api/services";
import type { TopSaleFilter } from "@/types/sale";

const load = async (params: TopSaleFilter) => {
  const res = await getTopsaleproduct(params);
  return (res.data.data ?? []).map((r) => ({
    name: r.product_name,
    branch: r.branch_name,
    value: r.total_qty,
    product_unit_name: r.product_unit_name
  }));
};
</script>

<template>
  <TopSaleList title="ផលិតផលលក់ច្រើនជាងគេ" :load="load" />
</template>