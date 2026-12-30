import { getBranch } from "@/api/services";
import { SelectOption } from "@/types/api";
import { Branch } from "@/types/branch";
import { ref } from "vue";
import { showError } from "./useErrorHandler";

export const useBranch = () => {
  const branches = ref<SelectOption[]>([]);
  const branchloading = ref<boolean>(false);
  const fetchBranch = async () => {
    branchloading.value = true;
    try {
      const res = await getBranch();
      branches.value = (res.data.data ?? []).map((r: Branch) => ({
        label: r.name,
        value: r.id,
      }));
    } catch (e) {
      showError(e);
    } finally {
      branchloading.value = false;
    }
  };
  return {
    branches,
    branchloading,
    fetchBranch,
  };
};
