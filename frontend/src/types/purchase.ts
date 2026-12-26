import type { PaginationFilter } from "./api";

export interface PurchaseFilter extends PaginationFilter {
  supplier_id?: number | null;
  date_from?: string;
  date_to?: string;
  branch_id?: number | null;
}

export interface Purchase {
  id: number;
  supplier_name: string;
  purchase_date: string;
  total: number;
  status: "completed" | "void";
  branch_name: string;
}

export interface PurchaseDetail extends Purchase {
  items: {
    id: number;
    product_name: string;
    unit: string;
    qty: number;
    cost_price: number;
  }[];
}

export interface PurchaseRequestCreate {
  supplier_id: number;
  purchase_date: string;
  items: { product_id: number; qty: number; cost_price: number }[];
}

export interface StockMovementFilter extends PaginationFilter {
  type?: string;
  branch_id?: number | null;
}

export interface StockMovement {
  id: number;
  product_name: string;
  type: "in" | "out" | "adjust";
  qty: number;
  reference_type: string | null;
  reference_id: number | null;
  created_at: string;
}