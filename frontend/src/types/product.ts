import { PaginationFilter } from "./api";

export interface ProductFilter extends PaginationFilter {
  name?: string;
  branch_id?: number | null;
  category_id?: number | null;
}

export interface ProductUnit {
  id: number;
  product_id?: number;
  unit_id: number;
  unit_name: string;
  factor: number;
  prices: Record<string, number>;
}

export interface Product {
  id: number;
  name: string;
  barcode: string | null;
  category_id: number | null;
  cateogry_name: string;
  cost_price: number;
  sale_price: number;
  stock_qty: number;
  min_stock: number;
  image: string | null;
  currency_symbol: string;
  branch_id: number;
  branch_name: string;
  base_unit_id: number;
  base_unit_name: string;
  units: ProductUnit[]
}

export interface ProductRequestCreate {
  name: string;
  barcode: string | null;
  category_id: number | null;
  // cost_price: number;
  // sale_price: number;
  // stock_qty: number;
  // min_stock: number;
  image?: File | null;
  branch_id: number | null;
  base_unit_id: number | null;
}

export interface ProductRequestUpdate {
  name?: string;
  barcode?: string | null;
  category_id?: number | null;
  cost_price?: number;
  sale_price?: number;
  stock_qty?: number;
  min_stock?: number;
  image?: File | null;
  remove_image?: boolean;
  branch_id: number | null;
  base_unit_id: number | null;
}
