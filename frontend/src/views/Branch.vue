<script setup lang="ts">
import { ref, reactive, computed, onMounted, nextTick } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import { getBranch, addBranch, updateBranch } from "@/api/services";
import type { Branch } from "@/types/branch.js";
import { showError } from "@/composables/useErrorHandler";

const columns = [
  { prop: "name", label: "ឈ្មោះ", minWidth: 200 },
  { prop: "status", label: "ស្ថានភាព", minWidth: 120 },
  { prop: "total_user", label: "អ្នកប្រើប្រាស់សរុប", minWidth: 200 },
];

const branches = ref<Branch[]>([]);
const loading = ref(false);

// add a display-only "status" field for the table
const rows = computed(() =>
  branches.value.map((b) => ({
    ...b,
    status: b.is_active ? "សកម្ម" : "អសកម្ម",
  }))
);

const fetchBranches = async () => {
  loading.value = true;
  try {
    const res = await getBranch();
    branches.value = res.data.data ?? [];
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const dialogVisible = ref(false);
const submitting = ref(false);
const editingId = ref<number | null>(null);
const formRef = ref<FormInstance>();

const form = reactive({
  name: "",
  is_active: true,
});

const rules: FormRules = {
  name: [{ required: true, message: "សូមបញ្ចូលឈ្មោះ", trigger: "blur" }],
};

const openAdd = () => {
  editingId.value = null;
  form.name = "";
  form.is_active = true;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const openEdit = (row: Branch) => {
  editingId.value = row.id;
  form.name = row.name;
  form.is_active = row.is_active;
  dialogVisible.value = true;
  nextTick(() => formRef.value?.clearValidate());
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const name = form.name.trim();

    if (editingId.value !== null) {
      await updateBranch(editingId.value, { name, is_active: form.is_active });
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addBranch({ name });
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchBranches();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

// quick toggle active/inactive from the table row
const togglingId = ref<number | null>(null);
const toggleActive = async (row: Branch, value: boolean) => {
  togglingId.value = row.id;
  try {
    await updateBranch(row.id, { is_active: value });
    row.is_active = value;
    ElMessage.success("បានកែប្រែដោយជោគជ័យ");
  } catch (e) {
    showError(e);
  } finally {
    togglingId.value = null;
  }
};

onMounted(fetchBranches);
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>សាខា</span>
      <app-button style="background-color: yellow;" icon="Plus" @click="openAdd">បន្ថែម</app-button>
    </div>

    <div class="panel__body">
      <app-table
        :data="rows"
        :columns="columns"
        :loading="loading"
        :show-pagination="false"
        show-index
      >
        <template #actions="{ row }">
          <el-switch
            :model-value="(row as Branch).is_active"
            :loading="togglingId === (row as Branch).id"
            style="margin-right: 12px"
            @change="(v: string | number | boolean) => toggleActive(row as Branch, Boolean(v))"
          />
          <app-button type="primary" icon="Edit" @click="openEdit(row as Branch)">កែប្រែ</app-button>
        </template>
      </app-table>
    </div>

    <app-dialog
      v-model="dialogVisible"
      :title="editingId !== null ? 'កែប្រែសាខា' : 'បន្ថែមសាខា'"
      :confirm-loading="submitting"
      @confirm="submit"
      @cancel="dialogVisible = false"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent>
        <app-input v-model="form.name" label="ឈ្មោះសាខា" prop="name" />
        <el-form-item v-if="editingId !== null" label="ស្ថានភាព">
          <el-switch v-model="form.is_active" active-text="សកម្ម" inactive-text="អសកម្ម" />
        </el-form-item>
      </el-form>
    </app-dialog>
  </div>
</template>