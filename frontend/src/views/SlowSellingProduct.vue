<script setup lang="ts">
import TopSaleList from "@/components/TopSaleList.vue";
import { getSlowsaleproduct } from "@/api/services";
import type { TopSaleFilter } from "@/types/sale";

const load = async (params: TopSaleFilter) => {
  const res = await getSlowsaleproduct(params);
  return (res.data.data ?? []).map((r) => ({
    name: r.product_name,
    branch: r.branch_name,
    value: r.total_qty,
    product_unit_name: r.product_unit_name
  }));
};
</script>

<template>
  <TopSaleList title="ផលិតផលលក់បានតិចជាងគេ" :load="load" :desc="true"/>
</template>