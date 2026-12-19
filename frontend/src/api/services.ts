import api from "./index";
import type { ApiResponse, PaginatedResponse } from "../types/api";
import type { AuthResponse, LoginRequest, RefreshTokenResponse, Role, UserDate, UserFilter, UserRequestCreate, UserRequestUpdate } from "../types/auth";
import type { AxiosResponse } from "axios";
import { Category, CategoryFilter, CategoryRequest, CategoryRequestUpdate } from "@/types/category";
import type { ProductRequestCreate, ProductRequestUpdate, ProductFilter } from "@/types/product";
import { CustomerFilter, CustomerRequestCreate, CustomerRequestUpdate } from "@/types/customer";
import type { SaleList, SaleDetail, SaleRequestCreate, PaymentCreate, SaleFilter, ItemAdd } from "@/types/sale";
import { Branch, BranchRequestCreate, BranchRequestUpdate } from "@/types/branch";
import { SettingFilter, SettingRequestCreate, SettingRequestUpdate } from "@/types/setting";
const toFormData = (data: Record<string, any>) => {
  const fd = new FormData();
  Object.entries(data).forEach(([k, v]) => {
    if (v === undefined || v === null) return; // skip so Go gets nil
    fd.append(k, v instanceof File ? v : String(v));
  });
  return fd;
};

export const login = (
  data: LoginRequest
): Promise<AxiosResponse<ApiResponse<AuthResponse>>> =>
  api.post<ApiResponse<AuthResponse>>("login", data)

export const getrole = () => api.get<ApiResponse<Role[]>>("view.role")
export const getUsers = (params: UserFilter) => api.get('/view.user', { params })
export const addUser = (data: UserRequestCreate) => api.post('/add.user', data)
export const updateUser = (id: number, data: UserRequestUpdate,) => api.put(`/update.user/${id}`, data)
export const addCategory = (data: CategoryRequest) => api.post("add.category", data)
export const updateCategory = (id: number, data: CategoryRequestUpdate) => api.put(`update.category/${id}`, data)
export const getCategry = (params?: CategoryFilter) => api.get("view.category", { params })
export const addProduct = (data: ProductRequestCreate) => api.post("add.product", toFormData(data),
  {
    headers: { "Content-Type": "multipart/form-data" },
  });
export const updateProduct = (id: number, data: ProductRequestUpdate) => api.put(`update.product/${id}`, toFormData(data),
  {
    headers: { "Content-Type": "multipart/form-data" },
  });
export const getProduct = (params: ProductFilter) => api.get('view.product', { params })
export const addCustomer = (data: CustomerRequestCreate) => api.post('add.customer', data)
export const updateCustomer = (id: number, data: CustomerRequestUpdate) => api.put(`update.customer/${id}`, data)
export const getCustomer = (params: CustomerFilter) => api.get('view.customer', { params })

export const getSales = (params: SaleFilter) => api.get('sales', { params })

export const getSale = (id: number) => api.get(`/sales/${id}`);
export const addSale = (data: SaleRequestCreate) => api.post("/sales", data);
export const addSalePayment = (id: number, data: PaymentCreate) => api.post(`/sales/${id}/payments`, data);
export const voidSale = (id: number) => api.put(`/sales/${id}/void`);
export const addSaleItems = (id: number, data: { items: { product_id: number; qty: number; discount: number }[] }) =>
  api.post(`/sales/${id}/items`, data);
export const addBranch = (data: BranchRequestCreate) => api.post("branch", data)
export const updateBranch = (id: number, data: BranchRequestUpdate) => api.put(`branch/${id}`, data)
export const getBranch = () => api.get<ApiResponse<Branch[]>>("branch")
export const addSetting = (data: SettingRequestCreate) => api.post("setting", data)
export const updateSetting = (id: number, data: SettingRequestUpdate) => api.put(`setting/${id}`, data)
export const getSetting = (params: SettingFilter) => api.get("setting", { params })