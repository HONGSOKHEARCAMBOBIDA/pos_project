// Shapes of the JSON the backend returns (see backend/internal/response).

/** Success: { "data": ... } */
export interface ApiSuccess<T> {
  data: T
}

/** Error: { "error": { "code": "...", "message": "..." } } */
export interface ApiErrorBody {
  error: {
    code: string
    message: string
  }
}

/** Payload of GET /api/v1/health */
export interface HealthData {
  status: string
  database: string
  time: string
}

export interface ApiResponse<T> {
  success: boolean;
  data: T;
  message?: string;
}

export interface PaginationMetadata {
  page: number
  pageSize: number
  totalCount: number
  totalPages: number
  hasNext: boolean
  hasPrev: boolean
  current: number
}

export interface PaginatedResponse<T> {
  data: T[]
  pagination: PaginationMetadata
}

export interface PaginationFilter {
  page: number;
  page_size: number
}

export interface SelectOption {
  label: string;
  value:  number;
}

export interface StatusOption {
  label: string;
  value: boolean;
}

export const statusOptions: StatusOption[] = [
  { label: "សកម្ម", value: true },
  { label: "អសកម្ម", value: false },
];

export const getStatusLabel = (value: boolean) =>
  statusOptions.find((s) => s.value === value)?.label ?? "";

