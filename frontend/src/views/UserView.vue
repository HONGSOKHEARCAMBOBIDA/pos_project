<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AppTable from "../components/AppTable.vue";
import AppButton from "../components/AppButton.vue";
import AppDialog from "../components/AppDialog.vue";
import AppInput from "../components/AppInput.vue";
import { getrole, getUsers, addUser, updateUser } from "@/api/services";
import type { Role } from "@/types/auth";
import { showError } from "@/composables/useErrorHandler";
import AppSelect from "@/components/AppSelect.vue";
import { SelectOption } from "@/types/api.js";
import { statusOptions,getStatusLabel } from "@/types/api.js";
import { getBranch } from "@/api/services";
import { Branch } from "@/types/branch.js";

interface User {
  id: number;
  name: string;
  username: string;
  role_id: number;
  role_name: string;
  branch_id: number;
  branch_name: string;
  is_active: boolean;
}

const columns = [
  { prop: "name", label: "ឈ្មោះ", minWidth: 150 },
  { prop: "username", label: "ឈ្មោះចូលប្រព័ន្ធ", minWidth: 150 },
  { prop: "role_name", label: "តួនាទី", minWidth: 120 },
  { prop: "branch_name", label: "សាខា", minWidth: 120 },
  { prop: "is_active", label: "ស្ថានភាព", slot: "status", width: 110, align: "center" },
];

const users = ref<User[]>([]);
const roles = ref<SelectOption[]>([]);
const branches = ref<SelectOption[]>([]);
const branch_id = ref<number | null>(null);
const loading = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const search = ref("");

const fetchUsers = async () => {
  loading.value = true;
  try {
    const res = await getUsers({
      page: page.value,
      page_size: pageSize.value,
      name: search.value.trim() || undefined,
      branch_id: branch_id.value,
    });
    users.value = res.data.data ?? [];
    total.value = res.data.pagination?.totalCount ?? 0; // adjust to your PaginationMetadata
    console.log(users.value)
  } catch (e) {
    showError(e);
  } finally {
    loading.value = false;
  }
};

const fetchRoles = async () => {
  try {
    const res = await getrole();
    roles.value = (res.data.data ?? []).map((r: Role) => ({
      label: r.name,
      value: r.id,
    }));
  } catch (e) {
    showError(e);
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
  fetchUsers();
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

const form = reactive({
  name: "",
  username: "",
  role_id: undefined as number | undefined,
  is_active: undefined as boolean | undefined,
  branch_id: undefined as number | undefined,
});

const rules: FormRules = {
  name: [{ required: true, message: "សូមបញ្ចូលឈ្មោះ", trigger: "blur" }],
  username: [{ required: true, message: "សូមបញ្ចូលឈ្មោះអ្នកប្រើប្រាស់", trigger: "blur" }],
  role_id: [{ required: true, message: "សូមជ្រើសរើសតួនាទី", trigger: "change" }],
  branch_id: [{ required: true, message: "សូមជ្រើសរើសសាខា", trigger: "change" }],
};

const openAdd = () => {
  editingId.value = null;
  Object.assign(form, { name: "", username: "", role_id: undefined,branch_id: undefined });
  dialogVisible.value = true;
};

const openEdit = (row: User) => {
  editingId.value = row.id;
  Object.assign(form, {
    name: row.name,
    username: row.username,
    role_id: row.role_id,
    is_active: row.is_active,
    branch_id: row.branch_id,
  });
  dialogVisible.value = true;
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const payload = {
      name: form.name.trim(),
      username: form.username.trim(),
      role_id: form.role_id as number,
      is_active: form.is_active as boolean,
      branch_id: form.branch_id as number
    };

    if (editingId.value) {
      await updateUser(editingId.value, payload);
      ElMessage.success("បានកែប្រែដោយជោគជ័យ");
    } else {
      await addUser(payload);
      ElMessage.success("បានបន្ថែមដោយជោគជ័យ");
    }

    dialogVisible.value = false;
    await fetchUsers();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchRoles();
  fetchBranch();
  fetchUsers();
});
</script>

<template>
  <div class="panel">
    <div class="panel__title">
      <span>អ្នកប្រើប្រាស់</span>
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
        <el-form-item>
          <app-select v-model="branch_id" :options="branches" placeholder="សាខា"></app-select>
          <app-button type="primary" icon="Search" @click="onSearch">ស្វែងរក</app-button>
          
          <app-button icon="RefreshLeft" @click="onReset">កំណត់ឡើងវិញ</app-button>
        </el-form-item>
      </el-form>

      <!-- Table -->
      <app-table
        :data="users"
        :columns="columns"
        :loading="loading"
        :total="total"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        show-index
        @page-change="fetchUsers"
      >
        <template #status="{ row }">
          <el-tag :type="row.is_active ? 'success' : 'info'" size="small">
            {{ getStatusLabel(row.is_active)}}
          </el-tag>
        </template>

        <template #actions="{ row }">
          <app-button type="primary" icon="Edit" @click="openEdit(row as User)">កែប្រែ</app-button>
        </template>
      </app-table>
    </div>

    <!-- Add / Edit dialog -->
    <app-dialog
      v-model="dialogVisible"
      :title="editingId ? 'កែប្រែអ្នកប្រើប្រាស់' : 'បន្ថែមអ្នកប្រើប្រាស់'"
      :confirm-loading="submitting"
      @confirm="submit"
      @cancel="dialogVisible = false"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent>
        <app-input v-model="form.name" label="ឈ្មោះអ្នកប្រើប្រាស់" prop="name" />
        <app-input v-model="form.username" label="ឈ្មោះចូលប្រព័ន្ធ" prop="username" />
        <app-select v-model="form.role_id" label="តួនាទី" prop="role_id" placeholder="ជ្រើសរើសតួនាទី" :options="roles"></app-select>
        <app-select v-model="form.branch_id" label="សាខា" prop="branch_id" placeholder="ជ្រើសរើសសាខា" :options="branches"></app-select>
        <app-select v-if="editingId" v-model="form.is_active" label="ស្ថានភាព"  placeholder="ជ្រើសរើសស្ថានភាព" :options="statusOptions"></app-select>
      </el-form>
    </app-dialog>
  </div>
</template>