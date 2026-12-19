import { PaginationFilter } from "./api";

export interface Setting {
  id: number;
  key: string;
  value: string | null;
  group: string;
  branch_id: number;
  branch_name: string;
}

export interface SettingRequestCreate {
  key: string;
  value: string | null;
  group: string;
  branch_id: number;
}

export interface SettingRequestUpdate {
  key?: string;
  value?: string | null;
  group?: string;
  branch_id?: number;
}

export interface SettingFilter extends PaginationFilter {
    branch_id?: number | null
}