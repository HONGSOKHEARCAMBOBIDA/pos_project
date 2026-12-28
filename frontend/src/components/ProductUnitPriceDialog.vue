<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ElMessage } from "element-plus";
import AppDialog from "@/components/AppDialog.vue";
import {
  getProductUnitPrice,
  addProductUnitPrice,
  updateProductUnitPrice,
} from "@/api/services";
import type { ProductUnitResponse } from "@/types/product_unit";
import { showError } from "@/composables/useErrorHandler";
import { useAuthStore } from "@/stores/auth";
import { currencyLabel } from "@/composables/currency";

const auth = useAuthStore()
const props = defineProps<{ row: ProductUnitResponse | null }>();
const visible = defineModel<boolean>({ required: true });

const priceTypes = [
  { type: "COST", label: "តម្លៃដើម" },
  { type: "SALE", label: "តម្លៃលក់" },
  { type: "WHOLESALE", label: "តម្លៃបោះដុំ" },
];

interface PriceLine {
  type: string;
  label: string;
  id: number | null; // null = not saved yet
  original: number | null;
  price: number | null | undefined;
}

const lines = ref<PriceLine[]>([]);
const loading = ref(false);
const loaded = ref(false);
const submitting = ref(false);

const title = computed(() => `តម្លៃតាមឯកតា: ${props.row?.unit_name ?? ""}`);

const fetchPrices = async () => {
  const unitId = props.row?.id;
  if (!unitId) return;
  loading.value = true;
  loaded.value = false;
  lines.value = [];
  try {
    const res = await getProductUnitPrice(unitId);
    if (props.row?.id !== unitId) return; // another row was opened
    const saved: any[] = res.data.data ?? [];
    lines.value = priceTypes.map((t) => {
      const found = saved.find((p) => p.price_type === t.type);
      return {
        ...t,
        id: found?.id ?? null,
        original: found?.price ?? null,
        price: found?.price ?? null,
      };
    });
    loaded.value = true;
  } catch (e) {
    showError(e);
  } finally {
    if (props.row?.id === unitId) loading.value = false;
  }
};

watch(visible, (open) => {
  if (open) fetchPrices();
});

const submit = async () => {
  // never save before existing prices are known, or we would create duplicates
  if (!props.row || !loaded.value || submitting.value) return;

  if (lines.value.some((l) => l.id && l.price == null)) {
    ElMessage.error("មិនអាចទុកតម្លៃដែលបានរក្សាទុកឱ្យទទេបានទេ");
    return;
  }

  submitting.value = true;
  try {
    for (const l of lines.value) {
      if (l.price == null || l.price === l.original) continue;
      if (l.id) {
        await updateProductUnitPrice(l.id, { price: l.price });
      } else {
        await addProductUnitPrice({
          product_unit_id: props.row.id,
          price_type: l.type,
          price: l.price,
        });
      }
    }
    ElMessage.success("បានរក្សាទុកដោយជោគជ័យ");
    visible.value = false;
  } catch (e) {
    showError(e);
    await fetchPrices(); // some rows may already be saved
  } finally {
    submitting.value = false;
  }
};
</script>

<template>
  <app-dialog
    v-model="visible"
    :title="`${title} គិតជាៈ ${currencyLabel(auth.currencySymbol)}`"
    :confirm-loading="submitting"
    @confirm="submit"
    @cancel="visible = false"
    show-close
  >
    <el-form v-loading="loading" label-position="top" @submit.prevent>
      <el-form-item v-for="l in lines" :key="l.type" :label="`${l.label}ក្នុង១${props.row?.unit_name}`">
        <el-input-number
          v-model="l.price"
          :min="0"
          :precision="2"
          :step="0.5"
          style="width: 100%"
        />
      </el-form-item>
    </el-form>
  </app-dialog>
</template>