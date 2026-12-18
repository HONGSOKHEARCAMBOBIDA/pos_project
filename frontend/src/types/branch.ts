export interface Branch {
  id: number
  name: string
  is_active: boolean
  user_count: number
}

export interface BranchRequestCreate {
  name: string
}

export interface BranchRequestUpdate {
  name?: string
  is_active?: boolean
}