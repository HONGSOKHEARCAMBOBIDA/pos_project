<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppSelect from "@/components/AppSelect.vue";
import {
  getUnit,
  getProductUnit,
  addProductUnit,
  updateProductUnit,
} from "@/api/services";
import type { SelectOption } from "@/types/api.js";
import type {
  ProductUnitResponse,
  ProductUnitRequestUpdate,
} from "@/types/product_unit";
import { showError } from "@/composables/useErrorHandler";
import ProductUnitPriceDialog from "@/components/ProductUnitPriceDialog.vue";
const columns = [
  { prop: "unit_name", label: "ឯកតា", minWidth: 140 },
  { prop: "factor", label: "ការបំប្លែង", slot: "factor", minWidth: 220 },
  { prop: "base_unit_name", label: "ឯកតា(គោល)", minWidth: 140 },
];


const route = useRoute();
const router = useRouter();


const product = computed(() => ({
  id: Number(route.params.id),
  name: String(route.query.name ?? ""),
  base_unit_id: Number(route.query.base_unit_id) || null,
  base_unit_name: String(route.query.base_unit_name ?? ""),
}));

const goBack = () => router.back();

const priceVisible = ref(false);
const priceRow = ref<ProductUnitResponse | null>(null);

const openPrice = (row: ProductUnitResponse) => {
  priceRow.value = row;
  priceVisible.value = true;
};


const units = ref<SelectOption[]>([]);

const fetchUnits = async () => {
  try {
    const res = await getUnit();
    units.value = (res.data.data ?? []).map((u: any) => ({
      label: u.name,
      value: u.id,
    }));
  } catch (e) {
    showError(e);
  }
};


const rows = ref<ProductUnitResponse[]>([]);
const loading = ref(false);
const page = ref(1);
const pageSize = ref(10);



const fetchProductUnits = async () => {
  const id = product.value.id;
  if (!id) return;
  loading.value = true;
  try {
    const res = await getProductUnit(id);
    if (product.value.id === id) rows.value = res.data.data ?? [];
  } catch (e) {
    showError(e);
  } finally {
    if (product.value.id === id) loading.value = false;
  }
};

watch(
  () => route.params.id,
  (id) => {
    if (!id) return;
    rows.value = [];
    fetchProductUnits();
  },
  { immediate: true },
);

interface AddItem {
  key: number;
  unit_id: number | null;
  factor: number | undefined;
}

let itemKey = 0;
const newItem = (): AddItem => ({
  key: ++itemKey,
  unit_id: null,
  factor: undefined,
});

const addVisible = ref(false);
const addItems = ref<AddItem[]>([]);
const submitting = ref(false);



const openAdd = () => {
  addItems.value = [newItem()];
  addVisible.value = true;
};

const submitAdd = async () => {
  if (submitting.value) return;
  if (addItems.value.some((i) => !i.unit_id || !i.factor || i.factor <= 0)) {
    ElMessage.error("សូមជ្រើសរើសឯកតា និងបញ្ចូលចំនួនឱ្យធំជាង 0");
    return;
  }

  submitting.value = true;
  try {
    await addProductUnit({
      product_id: product.value.id,
      items: addItems.value.map((i) => ({
        unit_id: i.unit_id!,
        factor: i.factor!,
      })),
    });
    ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    addVisible.value = false;
    await fetchProductUnits();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

/* ---------- edit dialog (one row) ---------- */
const editVisible = ref(false);
const editingRow = ref<ProductUnitResponse | null>(null);
const editForm = reactive({
  unit_id: null as number | null,
  factor: undefined as number | undefined,
});

const openEdit = (row: ProductUnitResponse) => {
  editingRow.value = row;
  editForm.unit_id = row.unit_id;
  editForm.factor = row.factor;
  editVisible.value = true;
};

const submitEdit = async () => {
  const row = editingRow.value;
  if (!row || submitting.value) return;
  if (!editForm.unit_id || !editForm.factor || editForm.factor <= 0) {
    ElMessage.error("សូមជ្រើសរើសឯកតា និងបញ្ចូលចំនួនឱ្យធំជាង 0");
    return;
  }

  // send only what changed
  const payload: ProductUnitRequestUpdate = {};
  if (editForm.unit_id !== row.unit_id) payload.unit_id = editForm.unit_id;
  if (editForm.factor !== row.factor) payload.factor = editForm.factor;
  if (!Object.keys(payload).length) {
    editVisible.value = false;
    return;
  }

  submitting.value = true;
  try {
    await updateProductUnit(row.id, payload);
    ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    editVisible.value = false;
    await fetchProductUnits();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(fetchUnits);
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ឯកតាផលិតផល: {{ product.name }}</span>
      <div>
        <app-button style="background-color: yellow;" icon="Back" @click="goBack">ត្រឡប់ក្រោយ</app-button>
        <app-button style="background-color: yellow;" icon="Plus" :disabled="loading" @click="openAdd">
          បន្ថែម
        </app-button>
      </div>
    </div>

    <div class="panel__body">
      <app-table
        :data="rows"
        :columns="columns"
        :loading="loading"
        :total="rows.length"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
      >
        <template #factor="{ row }">
          1 {{ row.unit_name }} = {{ row.factor }} {{ row.base_unit_name }}
        </template>

        <template #actions="{ row }">
          <app-button
            type="primary"
            icon="Edit"
            @click="openEdit(row as ProductUnitResponse)"
          >
            កែប្រែ
          </app-button>
<app-button style="background-color: darkorchid;color: white;" icon="Money" @click="openPrice(row as ProductUnitResponse)">
  តម្លៃ
</app-button>          
        </template>
      </app-table>
    </div>

    <!-- Add dialog -->
    <app-dialog
      v-model="addVisible"
      title="បន្ថែមឯកតាផលិតផល"
      :confirm-loading="submitting"
      @confirm="submitAdd"
      @cancel="addVisible = false"
      show-close
    >
      <el-form label-position="top" @submit.prevent>
        <el-row v-for="(item, index) in addItems" :key="item.key" :gutter="12">
          <el-col :span="11">
            <app-select
              v-model="item.unit_id"
              label="ឯកតា"
              placeholder="ជ្រើសរើសឯកតា"
              :options="units"
              clearable
            />
          </el-col>
          <el-col :span="9">
            <el-form-item :label="`ចំនួន (${product.base_unit_name ?? ''})`">
              <el-input-number
                v-model="item.factor"
                :min="0"
                :precision="2"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="4">
            <el-form-item label=" ">
              <app-button
                type="danger"
                icon="Delete"
                :disabled="addItems.length === 1"
                @click="addItems.splice(index, 1)"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <app-button icon="Plus" @click="addItems.push(newItem())">
          បន្ថែមជួរ
        </app-button>
      </el-form>
    </app-dialog>

    <!-- Edit dialog -->
    <app-dialog
      v-model="editVisible"
      title="កែប្រែឯកតាផលិតផល"
      :confirm-loading="submitting"
      @confirm="submitEdit"
      @cancel="editVisible = false"
      show-close
    >
      <el-form label-position="top" @submit.prevent>
        <app-select
          v-model="editForm.unit_id"
          label="ឯកតា"
          placeholder="ជ្រើសរើសឯកតា"
          :options="units"
        />
        <el-form-item :label="`ចំនួន (${product.base_unit_name ?? ''})`">
          <el-input-number
            v-model="editForm.factor"
            :min="0"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
    </app-dialog>
<product-unit-price-dialog v-model="priceVisible" :row="priceRow" />
  </div>
</template>
