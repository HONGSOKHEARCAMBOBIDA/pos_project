<script setup lang="ts">
import TopSaleList from "@/components/TopSaleList.vue";
import { getTopRevenue } from "@/api/services";
import type { TopSaleFilter } from "@/types/sale";

const load = async (params: TopSaleFilter) => {
  const res = await getTopRevenue(params);
  return (res.data.data ?? []).map((r) => ({
    name: r.product_name,
    branch: r.branch_name,
    value: r.revenue_usd,
  }));
};
</script>

<template>
  <TopSaleList title="ផលិតផលរកចំណូលច្រើនជាងគេ" :load="load" money />
</template>