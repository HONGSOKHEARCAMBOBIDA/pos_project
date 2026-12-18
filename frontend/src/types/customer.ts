import { PaginationFilter } from "./api"

export interface CustomerFilter extends PaginationFilter {
  name?: string
  branch_id?: number | null
}

export interface Customer {
    id: number
    name: string
    phone: string | null
    address: string | null
    points: number
    branch_name: string
    branch_id: number;
}

export interface CustomerRequestCreate {
    name: string
    phone?: string | null
    address?: string | null
    branch_id: number | null ;
}

export interface CustomerRequestUpdate {
    name?: string
    phone?: string | null
    address?: string | null
    branch_id?: number | null;
}

export interface CustomerForm {
  name: string
  phone: string
  address: string
  branch_id: number | null
}