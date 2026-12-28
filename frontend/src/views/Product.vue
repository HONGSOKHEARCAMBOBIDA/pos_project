<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount, watch } from "vue";
import {
  ElMessage,
  type FormInstance,
  type FormRules,
  type UploadFile,
} from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import {
  getProduct,
  addProduct,
  updateProduct,
  getCategry,
  getBranch,
  getUnit,
} from "@/api/services";
import type { Product } from "@/types/product";
import type { SelectOption } from "@/types/api.js";
import { showError } from "@/composables/useErrorHandler";
import { currencyLabel } from "@/composables/currency.js";
import { Branch } from "@/types/branch.js";
import AppSelect from "@/components/AppSelect.vue";
import { useRouter } from "vue-router";
// adjust to your static file route, e.g. r.Static("/storage", "./storage")

const FILE_BASE = import.meta.env.VITE_FILE_BASE_URL ?? "/files";
const imageUrl = (rel: string | null) => (rel ? `${FILE_BASE}/${rel}` : "");
const category_id = ref<number | null>(null);
const router = useRouter();

const openUnit = (row: Product) => {
  router.push({
    name: "ProductUnit",
    params: { id: row.id },
    query: {
      name: row.name,
      base_unit_id: row.base_unit_id,
      base_unit_name: row.base_unit_name,
    },
  });
};

const columns = [
  { prop: "image", label: "រូបភាព", slot: "image", width: 90, align: "center" },
  { prop: "name", label: "ឈ្មោះ", minWidth: 160 },
  { prop: "barcode", label: "បារកូដ", minWidth: 130 },
  { prop: "cateogry_name", label: "ប្រភេទ", minWidth: 120 },
  { prop: "base_unit_name", label: "ឯកតា(គោល)", minWidth: 120 },
  { prop: "units", label: "ឯកតា និងតម្លៃ", slot: "units", minWidth: 280 },
  {
    prop: "stock_qty",
    label: "ស្តុក",
    slot: "stock",
    width: 110,
    align: "center",
  },
  { prop: "branch_name", label: "សាខា", width: 110, align: "center" },
];

const units = ref<SelectOption[]>([]);
const products = ref<Product[]>([]);
const categories = ref<SelectOption[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const search = ref("");
const branches = ref<SelectOption[]>([]);
const branch_id = ref<number | null>(null);

const formatPrice = (value?: number) =>
  value == null ? "-" : value.toLocaleString();

const stockText = (row: Product) => {
  const big = [...(row.units ?? [])].sort((a, b) => b.factor - a.factor)[0];

  if (!big || big.factor <= 1 || row.stock_qty < big.factor) {
    return `${row.stock_qty} ${row.base_unit_name}`;
  }

  const qty = Math.floor(row.stock_qty / big.factor);
  const rest = Number((row.stock_qty % big.factor).toFixed(2));
  return (
    `${qty} ${big.unit_name}` + (rest ? ` ${rest} ${row.base_unit_name}` : "")
  );
};

const fetchBranch = async () => {
  try {
    const res = await getBranch();
    branches.value = (res.data.data ?? []).map((r: Branch) => ({
      label: r.name,
      value: r.id,
    }));
  } catch (e) {
    showError(e);
  }
};

const fetchProducts = async () => {
  loading.value = true;
  try {
    const res = await getProduct({
      page: page.value,
      page_size: pageSize.value,
      name: search.value.trim() || undefined,
      branch_id: branch_id.value,
      category_id: category_id.value,
    });
    products.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
    console.log(products.value);
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const fetchCategories = async () => {
  try {
    const res = await getCategry();
    categories.value = (res.data.data ?? []).map((c: any) => ({
      label: c.name,
      value: c.id,
    }));
  } catch (e) {
    showError(e);
  }
};

const fetchUnit = async () => {
  try {
    const res = await getUnit();
    units.value = (res.data.data ?? []).map((c: any) => ({
      label: c.name,
      value: c.id,
    }));
  } catch (e) {
    showError(e);
  }
};

const onSearch = () => {
  page.value = 1;
  fetchProducts();
};

const onReset = () => {
  branch_id.value = null;
  category_id.value = null;
  search.value = "";
  onSearch();
};

/* ---------- dialog / form ---------- */
const dialogVisible = ref(false);
const submitting = ref(false);
const editingId = ref<number | null>(null);
const formRef = ref<FormInstance>();

const form = reactive({
  name: "",
  barcode: "",
  category_id: undefined as number | undefined,
  cost_price: 0,
  sale_price: 0,
  stock_qty: 0,
  min_stock: 0,
  branch_id: null,
  base_unit_id: null,
});

// image state
const imageFile = ref<File | null>(null);
const previewUrl = ref(""); // local preview of newly chosen file
const currentImage = ref<string | null>(null); // existing image on server
const removeImage = ref(false);

const clearPreview = () => {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value);
  previewUrl.value = "";
};

const rules: FormRules = {
  name: [{ required: true, message: "សូមបញ្ចូលឈ្មោះ", trigger: "blur" }],
  sale_price: [
    { required: true, message: "សូមបញ្ចូលតម្លៃលក់", trigger: "blur" },
  ],
};

const resetForm = () => {
  Object.assign(form, {
    name: "",
    barcode: "",
    category_id: undefined,
    cost_price: 0,
    sale_price: 0,
    stock_qty: 0,
    min_stock: 0,
    branch_id: null,
    base_unit_id: null,
  });
  clearPreview();
  imageFile.value = null;
  currentImage.value = null;
  removeImage.value = false;
};

const openAdd = () => {
  editingId.value = null;
  resetForm();
  dialogVisible.value = true;
};

const openEdit = (row: Product) => {
  editingId.value = row.id;
  resetForm();
  Object.assign(form, {
    name: row.name,
    barcode: row.barcode ?? "",
    category_id: row.category_id ?? undefined,
    cost_price: row.cost_price,
    sale_price: row.sale_price,
    stock_qty: row.stock_qty,
    min_stock: row.min_stock,
    branch_id: row.branch_id,
    base_unit_id: row.base_unit_id,
  });
  currentImage.value = row.image;
  dialogVisible.value = true;
};

const onFileChange = (file: UploadFile) => {
  const raw = file.raw;
  if (!raw) return;
  if (!["image/jpeg", "image/png", "image/webp"].includes(raw.type)) {
    ElMessage.error("គាំទ្រតែ jpg, png, webp ប៉ុណ្ណោះ");
    return;
  }
  if (raw.size > 5 * 1024 * 1024) {
    ElMessage.error("រូបភាពធំជាង 5MB");
    return;
  }
  clearPreview();
  imageFile.value = raw;
  previewUrl.value = URL.createObjectURL(raw);
  removeImage.value = false;
};

const onRemoveImage = () => {
  clearPreview();
  imageFile.value = null;
  if (currentImage.value) removeImage.value = true;
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const payload = {
      name: form.name.trim(),
      // empty string would break the unique index, so send nothing
      barcode: form.barcode.trim() || null,
      category_id: form.category_id ?? null,
      cost_price: form.cost_price,
      sale_price: form.sale_price,
      stock_qty: form.stock_qty,
      min_stock: form.min_stock,
      image: imageFile.value,
      branch_id: form.branch_id,
      base_unit_id: form.base_unit_id,
    };

    if (editingId.value) {
      await updateProduct(editingId.value, {
        ...payload,
        remove_image: removeImage.value || undefined,
      });
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addProduct(payload);
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchProducts();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchBranch();
  fetchCategories();
  fetchUnit();
  fetchProducts();
});

onBeforeUnmount(clearPreview);
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ផលិតផល</span>
      <app-button icon="Plus" @click="openAdd">បន្ថែម</app-button>
    </div>

    <div class="panel__body">
      <!-- Filter -->
      <el-form inline @submit.prevent>
        <app-input
          v-model="search"
          placeholder="ស្វែងរកតាមឈ្មោះ"
          clearable
          @enter="onSearch"
        />
        <app-select
          v-model="branch_id"
          :options="branches"
          placeholder="សាខា"
        ></app-select>
        <app-select
          v-model="category_id"
          :options="categories"
          placeholder="ក្រុមផលិតផល"
        ></app-select>
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch"
            >ស្វែងរក</app-button
          >
          <app-button icon="RefreshLeft" @click="onReset"
            >កំណត់ឡើងវិញ</app-button
          >
        </el-form-item>
      </el-form>

      <!-- Table -->
      <app-table
        :data="products"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchProducts"
      >
        <template #image="{ row }">
          <el-image
            v-if="row.image"
            :src="imageUrl(row.image)"
            :preview-src-list="[imageUrl(row.image)]"
            preview-teleported
            fit="cover"
            style="width: 48px; height: 48px; border-radius: 4px"
          />
          <span v-else>-</span>
        </template>

        <template #units="{ row }">
          <div v-if="row.units?.length">
            <div v-for="u in row.units" :key="u.id" class="unit-line">
              <div>
                <el-tag size="small">
                  1{{ u.unit_name }} = {{ u.factor }}{{ row.base_unit_name }}
                </el-tag>

                <el-tag size="small" type="warning">
                  តម្លៃលក់រាយ {{ formatPrice(u.prices?.SALE) }}
                  {{ currencyLabel(row.currency_symbol) }}
                </el-tag>
              </div>

              <small class="text-danger">
                តម្លៃទិញចូល: {{ formatPrice(u.prices?.COST)
                }}{{ currencyLabel(row.currency_symbol) }} | តម្លៃបោះដុំ:
                {{ formatPrice(u.prices?.WHOLESALE)
                }}{{ currencyLabel(row.currency_symbol) }}
              </small>

              <el-divider style="margin: 0" border-style="dashed" />
            </div>
          </div>

          <span v-else>មិនទាន់មានឯកតា</span>
        </template>

        <template #stock="{ row }">
          <el-tag
            :type="row.stock_qty <= row.min_stock ? 'danger' : 'success'"
            size="small"
          >
            {{ stockText(row as Product) }}
          </el-tag>
        </template>

        <template #actions="{ row }">
          <app-button
            type="primary"
            icon="Edit"
            @click="openEdit(row as Product)"
          >
            កែប្រែ
          </app-button>
          <app-button
            style="background-color: green; color: white"
            icon="Box"
            @click="openUnit(row as Product)"
          >
            ឯកតា
          </app-button>
        </template>
      </app-table>
    </div>

    <!-- Add / Edit dialog -->
    <app-dialog
      v-model="dialogVisible"
      :title="editingId ? 'កែប្រែផលិតផល' : 'បន្ថែមផលិតផល'"
      :confirm-loading="submitting"
      @confirm="submit"
      @cancel="dialogVisible = false"
      show-close
    >
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <app-input v-model="form.name" label="ឈ្មោះផលិតផល" prop="name" />
          </el-col>
          <el-col :span="12">
            <app-select
              v-model="form.branch_id"
              label="សាខា"
              placeholder="ជ្រើសរើសសាខា"
              :options="branches"
              clearable
            />
          </el-col>
        </el-row>
        <app-input v-model="form.barcode" label="បារកូដ" prop="barcode" />
        <app-select
          v-model="form.category_id"
          label="ប្រភេទ"
          prop="category_id"
          placeholder="ជ្រើសរើសប្រភេទ"
          :options="categories"
          clearable
        />
        <app-select
          v-model="form.base_unit_id"
          label="ឯកតា(គោល)"
          prop="category_id"
          placeholder="ជ្រើសរើសឯកតា(គោល)"
          :options="units"
          clearable
        />
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="តម្លៃដើម" prop="cost_price">
              <el-input-number
                v-model="form.cost_price"
                :min="0"
                :precision="2"
                :step="0.5"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="តម្លៃលក់" prop="sale_price">
              <el-input-number
                v-model="form.sale_price"
                :min="0"
                :precision="2"
                :step="0.5"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="ចំនួនស្តុក" prop="stock_qty">
              <el-input-number
                v-model="form.stock_qty"
                :min="0"
                :precision="2"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="ស្តុកអប្បបរមា" prop="min_stock">
              <el-input-number
                v-model="form.min_stock"
                :min="0"
                :precision="2"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="រូបភាព">
          <div class="img-upload">
            <el-image
              v-if="previewUrl || (currentImage && !removeImage)"
              :src="previewUrl || imageUrl(currentImage)"
              fit="cover"
              class="img-upload__preview"
            />
            <div class="img-upload__actions">
              <el-upload
                :auto-upload="false"
                :show-file-list="false"
                :limit="1"
                accept=".jpg,.jpeg,.png,.webp"
                :on-change="onFileChange"
              >
                <app-button icon="Upload">ជ្រើសរើសរូបភាព</app-button>
              </el-upload>
              <app-button
                v-if="previewUrl || (currentImage && !removeImage)"
                type="danger"
                icon="Delete"
                @click="onRemoveImage"
              >
                លុបរូបភាព
              </app-button>
            </div>
          </div>
        </el-form-item>
      </el-form>
    </app-dialog>
  </div>
</template>

<style scoped>
.img-upload {
  display: flex;
  align-items: center;
  gap: 12px;
}
.img-upload__preview {
  width: 80px;
  height: 80px;
  border-radius: 6px;
  border: 1px solid var(--el-border-color);
}
.img-upload__actions {
  display: flex;
  gap: 8px;
}
.unit-line {
  padding: 4px 0;
}
.unit-line strong {
  margin-left: 8px;
}
.unit-line small {
  color: var(--el-text-color-secondary);
}
</style>
