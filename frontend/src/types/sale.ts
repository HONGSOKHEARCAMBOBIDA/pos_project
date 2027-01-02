export type SaleStatus = "completed" | "void" | "pending";
export type PayMethod = "cash" | "bank" | "card";
export type Currency = "USD" | "KHR";
import { PaginationFilter } from "./api";

export interface SaleList {
  id: number;
  invoice_no: string;
  sale_date: string;
  customer_name: string | null;
  cashier_name: string;
  total: number;
  paid_amount: number;
  currency: Currency;
  status: SaleStatus;
}

export interface SaleDialyReport {
  sale_date: string;
  branch_id: number;
  branch_name: string;
  currency: string;
  total_invoice: number;
  subtotal: number;
  discount: number;
  tax: number;
  total: number;
  paid_amount: number;
  due_amount: number;
  gross_profit: number
}

export interface SaleItem {
  id: number;
  product_id: number;
  product_name: string;
  qty: number;
  unit_price: number;
  discount: number;
  line_total: number;
}

export interface SalePayment {
  id: number;
  method: PayMethod;
  amount: number;
  paid_at: string;
  currency: Currency
}

export interface SaleDetail extends SaleList {
  subtotal: number;
  discount: number;
  tax: number;
  change_amount: number;
  exchange_rate: number;
  items: SaleItem[];
  payments: SalePayment[];
}

export interface SaleItemCreate {
  product_id: number;
  qty: number;
  discount: number;
  unit_id: number;
  price_type: string;
}

export interface PaymentCreate {
  method: PayMethod;
  amount: number;
  currency: Currency
}

export interface SaleRequestCreate {
  customer_id: number | null;
  discount: number;
  items: SaleItemCreate[];
  payments: PaymentCreate[];
}


export interface SaleFilter extends PaginationFilter {
  invoice_no?: string
  status?: string
  date_from?: string
  date_to?: string
  branch_id?: number | null
}

export interface ItemAdd {
  items: SaleItem
}

export interface TopSellingProduct {
  product_id: number
  product_name: string
  total_qty: number
  branch_id: number
  branch_name: string
  product_unit_name: string
}

export interface TopRevenueProduct {
  product_id: number
  product_name: string
  revenue_usd: number
  branch_id: number
  branch_name: string
}

export interface TopProfitProduct {
  product_id: number
  product_name: string
  profit_usd: number
  branch_id: number
  branch_name: string
}

export interface TopSellingCategory {
  category_id: number
  category_name: string
  total_qty: number
  branch_id: number
  branch_name: string
  product_unit_name: string
}

export interface TopSaleFilter {
  date_from?: string
  date_to?: string
  branch_id?: number | null
}