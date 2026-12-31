<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import { getCategry, addCategory, updateCategory, getBranch } from "@/api/services";
import type { Category } from "@/types/category.js";
import { showError } from "@/composables/useErrorHandler";
import { SelectOption } from "@/types/api.js";
import AppSelect from "@/components/AppSelect.vue";
import { Branch } from "@/types/branch.js";

const columns = [
  { prop: "name", label: "ឈ្មោះ", minWidth: 200 },
  { prop: "branch_name", label: "សាខា", width: 200 },
];

const categories = ref<Category[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const search = ref("");
const branches = ref<SelectOption[]>([]);
const branch_id = ref<number | null>(null);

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

const fetchCategories = async () => {
  loading.value = true;
  try {
    const res = await getCategry({
      page: page.value,
      page_size: pageSize.value,
      name: search.value.trim() || undefined,
      branch_id: branch_id.value,
    });
    categories.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
    console.log(categories.value)
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const onSearch = () => {
  page.value = 1;
  fetchCategories();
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

const form = reactive<{ name: string; branch_id: number | null }>({
  name: "",
  branch_id: null,
});

const rules: FormRules = {
  name: [{ required: true, message: "សូមបញ្ចូលឈ្មោះ", trigger: "blur" }],
  branch_id: [
    { required: true, message: "សូមជ្រើសរើសសាខា", trigger: "change" },
  ],
};

const openAdd = () => {
  editingId.value = null;
  form.name = "";
  form.branch_id = null;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const openEdit = (row: Category) => {
  editingId.value = row.id;
  form.name = row.name;
  form.branch_id = row.branch_id;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const payload = { name: form.name.trim(), branch_id: form.branch_id };

    if (editingId.value !== null) {
      await updateCategory(editingId.value, payload);
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addCategory(payload);
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchCategories();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(()=>{
  fetchBranch();
  fetchCategories();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ប្រភេទ</span>
      <app-button style="background-color: yellow;" icon="Plus" @click="openAdd">បន្ថែម</app-button>
    </div>
    <!-- Filter -->

    <div class="panel__body">
          <el-form inline @submit.prevent>
      <app-input
        v-model="search"
        placeholder="ស្វែងរកតាមឈ្មោះ"
        clearable
        @enter="onSearch"
      />
      <AppSelect
        v-model="branch_id"
        :options="branches"
        placeholder="សាខា"
      ></AppSelect>
      <el-form-item>
        <app-button type="primary" icon="Search" @click="onSearch"
          >ស្វែងរក</app-button
        >
        <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
      </el-form-item>
    </el-form>
      <app-table
        :data="categories"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchCategories"
      >
        <template #actions="{ row }">
          <app-button
            type="primary"
            icon="Edit"
            @click="openEdit(row as Category)"
            >កែប្រែ</app-button
          >
        </template>
      </app-table>
    </div>

    <app-dialog
      v-model="dialogVisible"
      :title="editingId !== null ? 'កែប្រែប្រភេទ' : 'បន្ថែមប្រភេទ'"
      :confirm-loading="submitting"
      @confirm="submit"
      @cancel="dialogVisible = false"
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
<app-input v-model="form.name" label="ឈ្មោះប្រភេទ" prop="name" />
          </el-col>
          <el-col :span="12">
<AppSelect v-model="form.branch_id" label="សាខា" prop="branch_id" placeholder="ជ្រើសរើសសាខា" :options="branches"></AppSelect>
          </el-col>
        </el-row>
      </el-form>
    </app-dialog>
  </div>
</template>
