<script setup lang="ts">
import TopSaleList from "@/components/TopSaleList.vue";
import { getTopProfit } from "@/api/services";
import type { TopSaleFilter } from "@/types/sale";

const load = async (params: TopSaleFilter) => {
  const res = await getTopProfit(params);
  return (res.data.data ?? []).map((r) => ({
    name: r.product_name,
    branch: r.branch_name,
    value: r.profit_usd,
  }));
};
</script>

<template>
  <TopSaleList title="ផលិតផលចំណេញច្រើនជាងគេ" :load="load" money />
</template>