import api from "./index";
import type { ApiResponse, PaginatedResponse } from "../types/api";
import type { AuthResponse, LoginRequest, RefreshTokenResponse, Role, UserDate, UserFilter, UserRequestCreate, UserRequestUpdate } from "../types/auth";
import type { AxiosResponse } from "axios";
import { Category, CategoryFilter, CategoryRequest, CategoryRequestUpdate } from "@/types/category";
import type { ProductRequestCreate, ProductRequestUpdate, ProductFilter } from "@/types/product";
import { CustomerFilter, CustomerRequestCreate, CustomerRequestUpdate } from "@/types/customer";
import type { SaleList, SaleDetail, SaleRequestCreate, PaymentCreate, SaleFilter, ItemAdd, TopSaleFilter, TopSellingProduct, TopRevenueProduct, TopProfitProduct, TopSellingCategory } from "@/types/sale";
import { Branch, BranchRequestCreate, BranchRequestUpdate } from "@/types/branch";
import { SettingFilter, SettingRequestCreate, SettingRequestUpdate } from "@/types/setting";
import { SupplierFilter, SupplierRequestCreate, SupplierRequestUpdate } from "@/types/supplier";
import type { PurchaseFilter, PurchaseRequestCreate, StockMovementFilter } from "@/types/purchase"
import { Unit } from "@/types/unit";
import { ProductUnitRequestCreate, ProductUnitRequestUpdate, ProductUnitResponse } from "@/types/product_unit";
import { ProductUnitPriceRequestCreate, ProductUnitPriceRequestUpdate } from "@/types/product_unit_price";
import { PaymentFilter } from "@/types/payment";
import { ExchangeRateRequestCreate } from "@/types/exchange_rate";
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
export const getSalesPending = (params: SaleFilter) => api.get('sales.pending', { params })
export const getSaleDaily = (params: SaleFilter) => api.get('sale.daily', { params })
export const getSaleMonthly = (params: SaleFilter) => api.get('sale.monthly', { params })
export const getSaleYearly = (params: SaleFilter) => api.get('sale.yearly', { params })
export const getTopsaleproduct = (params: TopSaleFilter) => api.get<ApiResponse<TopSellingProduct[]>>('top.sale.product', { params })
export const getSlowsaleproduct = (params: TopSaleFilter) => api.get<ApiResponse<TopSellingProduct[]>>('slow.sale.product', { params })
export const getTopRevenue = (params: TopSaleFilter) => api.get<ApiResponse<TopRevenueProduct[]>>('top.revenue', { params })
export const getTopProfit = (params: TopSaleFilter) => api.get<ApiResponse<TopProfitProduct[]>>('top.profit', { params })
export const getTopSaleCategory = (params: TopSaleFilter) => api.get<ApiResponse<TopSellingCategory[]>>('top.sale.category', { params })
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

export const addSupplier = (data: SupplierRequestCreate) => api.post('supplier', data)
export const updateSupplier = (id: number, data: SupplierRequestUpdate) => api.put(`supplier/${id}`, data)
export const getSupplier = (params: SupplierFilter) => api.get('supplier', { params })

export const getPurchases = (params: PurchaseFilter) => api.get('purchase', { params })
export const getPurchase = (id: number) => api.get(`purchase/${id}`)
export const addPurchase = (data: PurchaseRequestCreate, branch_id: number) =>
  api.post('purchase', data, { params: { branch_id } })
export const voidPurchase = (id: number) => api.put(`purchase/${id}/void`)

export const getStockMovements = (params: StockMovementFilter) => api.get('stock-movement', { params })
export const adjustStock = (data: { product_id: number; counted_qty: number }, branch_id: number) =>
  api.post('stock/adjust', data, { params: { branch_id } })

export const getUnit = () => api.get<ApiResponse<Unit[]>>('unit')

export const getProductUnit = (id: number) => api.get<ApiResponse<ProductUnitResponse[]>>(`product.unit/${id}`)
export const addProductUnit = (data: ProductUnitRequestCreate) => api.post("product.unit", data)
export const updateProductUnit = (id: number, data: ProductUnitRequestUpdate) => api.put(`product.unit/${id}`, data)

export const getProductUnitPrice = (id: number) => api.get(`product.unit.price/${id}`)
export const addProductUnitPrice = (data: ProductUnitPriceRequestCreate) => api.post("product.unit.price", data)
export const updateProductUnitPrice = (id: number, data: ProductUnitPriceRequestUpdate) => api.put(`product.unit.price/${id}`, data)

export const getPayment = (params: PaymentFilter) => api.get('payment', { params })

export const addExchangeRate = (data: ExchangeRateRequestCreate) => api.post("exchange.rate",data)
export const getExchangeRate = () => api.get("exchange.rate")