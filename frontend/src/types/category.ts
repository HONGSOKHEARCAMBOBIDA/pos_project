import { PaginationFilter } from "./api"

export interface Category {
    id: number
    name: string
    branch_name: string
    branch_id: number;    
}

export interface CategoryRequest {
    name: string
}

export interface CategoryRequestUpdate {
    name?: string
}

export interface CategoryFilter extends PaginationFilter {
    name?: string
    branch_id?: number | null
}