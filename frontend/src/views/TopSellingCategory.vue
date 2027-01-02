<script setup lang="ts">
import TopSaleList from "@/components/TopSaleList.vue";
import { getTopSaleCategory } from "@/api/services";
import type { TopSaleFilter } from "@/types/sale";

const load = async (params: TopSaleFilter) => {
  const res = await getTopSaleCategory(params);
  console.log(res.data.data)
  return (res.data.data ?? []).map((r) => ({
    name: r.category_name,
    branch: r.branch_name,
    value: r.total_qty,
    product_unit_name: r.product_unit_name
  }));
};
</script>

<template>
  <TopSaleList title="ប្រភេទផលិតផលលក់ដាច់ជាងគេ" :load="load" />
</template>