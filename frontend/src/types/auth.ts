import { PaginationFilter } from "./api";

export interface AuthUser {
  id: number;
  name: string;
}

export interface AuthResponse {
  access_token: string
  id: number
  name: string
  currency_symbol: string
  app_name: string
  phone: string
  theme_navy: string
}

export interface RefreshTokenResponse {
  access_token: string;
  refresh_token: string;
  permissions: string[];
}

export interface LoginRequest {
  username: string;
  password_hash: string;
}

export interface Permission {
  name: string;
}


export interface UserDate {
  id: number
  name: string
  role_name: string
  role_id: number
  level: number
  permissions: Permission[]
}

export interface Role {
  id: number
  name: string
}

export interface UserFilter extends PaginationFilter {
  name?: string
   branch_id?: number | null
}

export interface UserRequestCreate {
  name: string;
  username: string;
  role_id: number;
  branch_id: number;
}

export interface UserRequestUpdate {
  name?: string;
  username?: string;
  role_id?: number;
  is_active?: boolean;
  branch_id?: number;
}