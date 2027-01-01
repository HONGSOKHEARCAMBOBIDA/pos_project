<script setup lang="ts">
import { ref, reactive } from "vue";
import { useRouter } from "vue-router";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import axios from "axios";
import { useAuthStore } from "@/stores/auth";
import { login } from "../api/services";
import AppButton from "../components/AppButton.vue";
import AppInput from "../components/AppInput.vue";
import type { LoginRequest } from "../types/auth";
import AppCard from "../components/AppCard.vue";
import { Eleme } from "@element-plus/icons-vue";
import { showError } from "@/composables/useErrorHandler";
const router = useRouter();
const auth = useAuthStore();


// Loading state
const loading = ref<boolean>(false);

// Form reference
const formRef = ref<FormInstance>();

// Form data
const form = reactive<LoginRequest>({
  username: "",
  password_hash: "",
});

// Form validation rules
const rules: FormRules<LoginRequest> = {
  username: [
    {
      required: true,
      message: "សូមបញ្ចូលលេខទូរសព្ទ",
      trigger: "blur",
    },
  ],
  password_hash: [
    {
      required: true,
      message: "សូមបញ្ចូលពាក្យសម្ងាត់",
      trigger: "blur",
    },
  ],
};

// Login function
const handleLogin = async (): Promise<void> => {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();

    loading.value = true;

    const res = await login({
      username: form.username,
      password_hash: form.password_hash,
    });
    auth.setAuth(res.data.data)

    await router.push("/sales");

    ElMessage.success("ចូលប្រព័ន្ធបានជោគជ័យ");
  } catch (error: unknown) {
    showError(error)
  } finally {
    loading.value = false;
  }
};
</script>

<template>
  <div class="body">
    <AppCard title="" shadow="never" :padding="24">
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        @submit.prevent="handleLogin"
      >
        <div class="form-title">
          សូមចូលគណនីរបស់អ្នក
        </div>

        <AppInput
          v-model.trim="form.username"
          placeholder="គណនី"
          prop="username"
        />

        <AppInput
          v-model="form.password_hash"
          placeholder="ពាក្យសម្ងាត់"
          prop="password_hash"
          type="password"
        />

        <AppButton
          size="small"
          type="primary"
          dark
          :loading-icon="Eleme"
          :loading="loading"
          native-type="submit"
          block
        >
          ចូលប្រព័ន្ធ
        </AppButton>
      </el-form>
    </AppCard>
  </div>
</template>

<style scoped>
.body {
  min-height: 100vh;
  background-color: #605ca8;
  display: flex;
  justify-content: center;
  align-items: center;
}

.form-title {
  text-align: center;
  margin-bottom: 20px;
  font-size: 18px;
  font-weight: 600;
}
</style>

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
.toolbar__name { font-weight: bold; }
.toolbar__status { display: flex; align-items: center; gap: 6px; font-size: 12px; }
.led {
  width: 10px;
  height: 10px;
  border: 1px solid rgba(0, 0, 0, 0.5);
  background: #9aa3ad;
}
.led--online { background: #3fae49; }
.led--offline { background: #d23b3b; }
</style>
