import { PaginationFilter } from "./api";

export interface SupplierFilter extends PaginationFilter {
  name?: string;
  branch_id?: number | null;
}

export interface Supplier {
  id: number;
  name: string;
  phone: string | null;
  address: string | null;
  branch_name: string;
  branch_id: number;
}

export interface SupplierRequestCreate {
  name: string;
  phone?: string | null;
  address?: string | null;
  branch_id: number | null;
}

export interface SupplierRequestUpdate {
  name?: string;
  phone?: string | null;
  address?: string | null;
  branch_id?: number | null;
}

export interface SupplierForm {
  name: string;
  phone: string;
  address: string;
  branch_id: number | null;
}
