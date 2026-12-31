<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import AppSelect from "@/components/AppSelect.vue";
import {
  getSetting,
  addSetting,
  updateSetting,
  getBranch,
} from "@/api/services";
import type { Setting } from "@/types/setting.js";
import type { Branch } from "@/types/branch.js";
import type { SelectOption } from "@/types/api.js";
import { showError } from "@/composables/useErrorHandler";

const columns = [
  { prop: "key", label: "សោ (Key)", minWidth: 200 },
  { prop: "value", label: "តម្លៃ", minWidth: 250 },
  { prop: "group", label: "ក្រុម", width: 160 },
  { prop: "branch_name", label: "សាខា", width: 200 },
];

const settings = ref<Setting[]>([]);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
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

const fetchSettings = async () => {
  loading.value = true;
  try {
    const res = await getSetting({
      page: page.value,
      page_size: pageSize.value,
      branch_id: branch_id.value,
    });
    settings.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0;
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const onSearch = () => {
  page.value = 1;
  fetchSettings();
};

const onReset = () => {
  branch_id.value = null;
  onSearch();
};

const dialogVisible = ref(false);
const submitting = ref(false);
const editingId = ref<number | null>(null);
const formRef = ref<FormInstance>();

const form = reactive<{
  key: string;
  value: string;
  group: string;
  branch_id: number | null;
}>({
  key: "",
  value: "",
  group: "",
  branch_id: null,
});

const rules: FormRules = {
  key: [{ required: true, message: "សូមបញ្ចូលសោ", trigger: "blur" }],
  group: [{ required: true, message: "សូមបញ្ចូលក្រុម", trigger: "blur" }],
  branch_id: [
    { required: true, message: "សូមជ្រើសរើសសាខា", trigger: "change" },
  ],
};

const openAdd = () => {
  editingId.value = null;
  form.key = "";
  form.value = "";
  form.group = "";
  form.branch_id = null;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const openEdit = (row: Setting) => {
  editingId.value = row.id;
  form.key = row.key;
  form.value = row.value ?? "";
  form.group = row.group;
  form.branch_id = row.branch_id;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const openCopy = (row: Setting) => {
  form.key = row.key;
  form.value = row.value ?? "";
  form.group = row.group;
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
    const payload = {
      key: form.key.trim(),
      value: form.value.trim() || null,
      group: form.group.trim(),
      branch_id: form.branch_id as number,
    };

    if (editingId.value !== null) {
      await updateSetting(editingId.value, payload);
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addSetting(payload);
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchSettings();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchBranch();
  fetchSettings();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>ការកំណត់</span>
      <app-button style="background-color: yellow;" icon="Plus" @click="openAdd">បន្ថែម</app-button>
    </div>

    <div class="panel__body">
      <!-- Filter -->
      <el-form inline @submit.prevent>
        <AppSelect
          v-model="branch_id"
          :options="branches"
          placeholder="សាខា"
        ></AppSelect>
        <el-form-item>
          <app-button type="primary" icon="Search" @click="onSearch"
            >ស្វែងរក</app-button
          >
          <app-button icon="RefreshLeft" @click="onReset"
            >កំណត់ឡើងវិញ</app-button
          >
        </el-form-item>
      </el-form>

      <app-table
        :data="settings"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchSettings"
      >
        <template #actions="{ row }">
          <app-button
            type="primary"
            icon="CopyDocument"
            @click="openCopy(row as Setting)"
            >ចម្លង</app-button
          >
          <app-button
            type="primary"
            icon="Edit"
            @click="openEdit(row as Setting)"
            >កែប្រែ</app-button
          >
        </template>
      </app-table>
    </div>

    <app-dialog
      v-model="dialogVisible"
      :title="editingId !== null ? 'កែប្រែការកំណត់' : 'បន្ថែមការកំណត់'"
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
            <app-input v-model="form.key" label="សោ (Key)" prop="key" />
          </el-col>
          <el-col :span="12">
            <app-input v-model="form.group" label="ក្រុម" prop="group" />
          </el-col>
          <el-col :span="24">
            <app-input
              v-model="form.value"
              label="តម្លៃ"
              prop="value"
              type="textarea"
              :rows="3"
            />
          </el-col>
          <el-col :span="24">
            <AppSelect
              v-model="form.branch_id"
              label="សាខា"
              prop="branch_id"
              placeholder="ជ្រើសរើសសាខា"
              :options="branches"
            ></AppSelect>
          </el-col>
        </el-row>
      </el-form>
    </app-dialog>
  </div>
</template>