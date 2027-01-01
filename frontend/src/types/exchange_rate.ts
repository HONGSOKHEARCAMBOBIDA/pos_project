export interface ExchangeRateRequestCreate {
  branch_id: number | null;
  usd_to_khr: number;
}

export interface ExchangeRate {
  id: number;
  branch_id: number | null;
  usd_to_khr: number;
}