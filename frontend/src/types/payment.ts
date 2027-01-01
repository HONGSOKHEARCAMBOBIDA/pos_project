import { PaginationFilter } from "./api";
import { SaleList } from "./sale";

export interface Payment extends SaleList {
    sale_id: number;
    method: string;
    amount: number;
    paid_at: string
}

export interface PaymentFilter extends PaginationFilter {
    invoice_no?: string
    status?: string
    date_from?: string
    date_to?: string
    branch_id?: number | null
}