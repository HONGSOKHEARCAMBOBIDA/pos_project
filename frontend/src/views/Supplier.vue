<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import AppSelect from "@/components/AppSelect.vue";
import { getSupplier, addSupplier, updateSupplier, getBranch } from "@/api/services";
import { showError } from "@/composables/useErrorHandler";
import type { Supplier, SupplierForm, SupplierRequestCreate } from "@/types/supplier";
import type { SelectOption } from "@/types/api.js";
import type { Branch } from "@/types/branch.js";

const columns = [
  { prop: "name", label: "ឈ្មោះ", minWidth: 150 },
  { prop: "phone", label: "លេខទូរស័ព្ទ", minWidth: 140, slot: "phone" },
  { prop: "address", label: "អាសយដ្ឋាន", minWidth: 200, slot: "address" },
  { prop: "branch_name", label: "សាខា", minWidth: 200 },
];

const suppliers = ref<Supplier[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const search = ref("");
const branches = ref<SelectOption[]>([]);
const branch_id = ref<number | null>(null);

const fetchSuppliers = async () => {
  loading.value = true;
  try {
    const res = await getSupplier({
      page: page.value,
      page_size: pageSize.value,
      name: search.value.trim() || undefined,
      branch_id: branch_id.value,
    });
    suppliers.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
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

const onSearch = () => {
  page.value = 1;
  fetchSuppliers();
};

const onReset = () => {
  search.value = "";
  branch_id.value = null;
  onSearch();
};

const dialogVisible = ref(false);
const submitting = ref(false);
const editingId = ref<number | null>(null);
const formRef = ref<FormInstance>();

const emptyForm = (): SupplierForm => ({
  name: "",
  phone: "",
  address: "",
  branch_id: null,
});

const form = reactive<SupplierForm>(emptyForm());

const rules: FormRules = {
  name: [{ required: true, whitespace: true, message: "សូមបញ្ចូលឈ្មោះ", trigger: "blur" }],
  branch_id: [{ required: true, message: "សូមជ្រើសរើសសាខា", trigger: "change" }],
};

const openDialog = async () => {
  dialogVisible.value = true;
  // wait for the form to update, then remove old validation messages
  await nextTick();
  formRef.value?.clearValidate();
};

const openAdd = () => {
  editingId.value = null;
  Object.assign(form, emptyForm());
  openDialog();
};

const openEdit = (row: Supplier) => {
  editingId.value = row.id;
  Object.assign(form, {
    name: row.name,
    phone: row.phone ?? "",
    address: row.address ?? "",
    branch_id: row.branch_id,
  });
  openDialog();
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    // Backend uses pointer fields: null/undefined = "don't change",
    // "" = clear the value. So we always send strings.
    const payload: SupplierRequestCreate = {
      name: form.name.trim(),
      phone: form.phone.trim(),
      address: form.address.trim(),
      branch_id: form.branch_id,
    };

    if (editingId.value !== null) {
      await updateSupplier(editingId.value, payload);
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addSupplier(payload);
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchSuppliers();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchSuppliers();
  fetchBranch();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>អ្នកផ្គត់ផ្គង់</span>
      <app-button style="background-color: yellow;" icon="Plus" @click="openAdd">បន្ថែម</app-button>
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
        <app-select v-model="branch_id" :options="branches" placeholder="សាខា" />
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <!-- Table -->
      <app-table
        :data="suppliers"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchSuppliers"
      >
        <template #phone="{ row }">{{ row.phone || "-" }}</template>
        <template #address="{ row }">{{ row.address || "-" }}</template>

        <template #actions="{ row }">
          <app-button type="primary" icon="Edit" @click="openEdit(row as Supplier)">កែប្រែ</app-button>
        </template>
      </app-table>
    </div>

    <!-- Add / Edit dialog -->
    <app-dialog
      v-model="dialogVisible"
      :title="editingId !== null ? 'កែប្រែអ្នកផ្គត់ផ្គង់' : 'បន្ថែមអ្នកផ្គត់ផ្គង់'"
      :confirm-loading="submitting"
      @confirm="submit"
      @cancel="dialogVisible = false"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent>
        <app-input v-model="form.name" label="ឈ្មោះ" prop="name" />
        <app-input v-model="form.phone" label="លេខទូរស័ព្ទ" prop="phone" />
        <app-input v-model="form.address" label="អាសយដ្ឋាន" prop="address" />
        <app-select
          v-model="form.branch_id"
          label="សាខា"
          prop="branch_id"
          placeholder="ជ្រើសរើសសាខា"
          :options="branches"
        />
      </el-form>
    </app-dialog>
  </div>
</template>