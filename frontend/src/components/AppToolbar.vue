<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import { useAppStore } from "@/stores/app";
import { useAuthStore } from "@/stores/auth";
import { currencyLabel } from "@/composables/currency";
import { useBranch } from "@/composables/useBranch";
import { showError } from "@/composables/useErrorHandler";
import { addExchangeRate, getExchangeRate } from "@/api/services";
import type {
  ExchangeRate,
  ExchangeRateRequestCreate,
} from "@/types/exchange_rate";
import AppButton from "@/components/AppButton.vue";
import AppDialog from "@/components/AppDialog.vue";
import AppSelect from "@/components/AppSelect.vue";

const app = useAppStore();
const auth = useAuthStore();
const label = computed(() => {
  if (app.backendStatus === "online") return "Online";
  if (app.backendStatus === "offline") return "Offline";
  return "Checking";
});

const { branches, fetchBranch } = useBranch();

const currentRate = ref<ExchangeRate | null>(null);
const rateText = computed(() =>
  currentRate.value?.usd_to_khr
    ? `1 USD = ${currentRate.value.usd_to_khr.toLocaleString("en-US")} ៛`
    : "មិនទាន់កំណត់",
);

const fetchRate = async () => {
  try {
    const res = await getExchangeRate();
    currentRate.value = res.data.data ?? null;
  } catch (e) {
    currentRate.value = null;
    showError(e);
  }
};

const dialogVisible = ref(false);
const submitting = ref(false);
const formRef = ref<FormInstance>();

const form = reactive<{
  branch_id: number | undefined;
  usd_to_khr: number | undefined;
}>({
  branch_id: undefined,
  usd_to_khr: undefined,
});

const rules: FormRules = {
  branch_id: [
    { required: true, message: "សូមជ្រើសរើសសាខា", trigger: "change" },
  ],
  usd_to_khr: [
    { required: true, message: "សូមបញ្ចូលអត្រាប្តូរប្រាក់", trigger: "blur" },
  ],
};

const openDialog = () => {
  form.branch_id = currentRate.value?.branch_id || undefined;
  form.usd_to_khr = currentRate.value?.usd_to_khr || undefined;
  formRef.value?.clearValidate();
  dialogVisible.value = true;
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  submitting.value = true;
  try {
    const payload: ExchangeRateRequestCreate = {
      branch_id: form.branch_id ?? null,
      usd_to_khr: form.usd_to_khr!,
    };
    await addExchangeRate(payload);
    ElMessage.success("បានរក្សាទុកដោយជោគជ័យ");

    dialogVisible.value = false;
    await fetchRate();
  } catch (e) {
    showError(e);
  } finally {
    submitting.value = false;
  }
};

onMounted(() => {
  fetchRate();
  fetchBranch();
});
</script>

<template>
  <header class="toolbar">
    <span class="toolbar__name">{{ auth.appName }}</span>
    <span class="toolbar__name toolbar__highlight">
      រូបិយប័ណ្ណដែលកំពុងប្រើៈ {{ currencyLabel(auth.currencySymbol) }}
    </span>
    <span class="toolbar__status">
      <i class="led" :class="`led--${app.backendStatus}`"></i>
      Backend: {{ label }} |
      <span class="toolbar__highlight">{{ auth.user }}</span> | {{ rateText }}
      <app-button style="background-color: darkorchid;color: white;"  size="small" icon="Edit" @click="openDialog"
        >អត្រាប្តូរប្រាក់</app-button
      >
    </span>

    <Teleport to="body">
      <app-dialog
        v-model="dialogVisible"
        title="កំណត់អត្រាប្តូរប្រាក់"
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
          <app-select
            v-model="form.branch_id"
            label="សាខា"
            prop="branch_id"
            placeholder="ជ្រើសរើសសាខា"
            :options="branches"
          />
          <el-form-item label="1 USD = ? KHR" prop="usd_to_khr">
            <el-input-number
              v-model="form.usd_to_khr"
              :min="1"
              :precision="2"
              :controls="false"
              placeholder="4100"
              style="width: 100%"
            />
          </el-form-item>
        </el-form>
      </app-dialog>
    </Teleport>
  </header>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 10px;
  height: 32px;
  background: var(--navy);
  color: #fff;
  border-bottom: 1px solid var(--navy-dark);
}
.toolbar__name {
  font-weight: bold;
  white-space: nowrap;
}
.toolbar__highlight {
  color: yellow;
}
.toolbar__status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  white-space: nowrap;
}
.led {
  width: 10px;
  height: 10px;
  border: 1px solid rgba(0, 0, 0, 0.5);
  background: #9aa3ad;
}
.led--online {
  background: #3fae49;
}
.led--offline {
  background: #d23b3b;
}
</style>
