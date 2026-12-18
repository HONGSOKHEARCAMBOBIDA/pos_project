import { http } from './http'
import type { ApiSuccess, HealthData } from '@/types/api'

/** Calls GET /api/v1/health. Pass silent=false to show an error popup on failure. */
export async function fetchHealth(silent = true): Promise<HealthData> {
  const res = await http.get<ApiSuccess<HealthData>>('/health', { silent })
  return res.data.data
}
