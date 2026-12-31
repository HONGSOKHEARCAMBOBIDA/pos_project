import axios from "axios";
import { ElMessage } from "element-plus";

export const showError = (err: unknown): void => {
  if (axios.isAxiosError<{ error?: string }>(err)) {
    ElMessage.error(
      err.response?.data?.error ?? err.message
    );
  } else if (err instanceof Error) {
    ElMessage.error(err.message);
  } else {
    ElMessage.error("មានបញ្ហាមិនរំពឹងទុក");
  }
};