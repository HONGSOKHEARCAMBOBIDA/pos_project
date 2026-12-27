export interface ProductUnitResponse {
    id: number;
    product_id: number;
    unit_id: number;
    unit_name: string;
    factor: number;
    base_unit_id: number;
    base_unit_name: string;
}

export interface ProductUnitItemInput {
    unit_id: number;
    factor: number;
}

export interface ProductUnitRequestCreate {
    product_id: number;
    items: ProductUnitItemInput[];
}

export interface ProductUnitRequestUpdate {
    unit_id?: number;
    factor?: number;
}