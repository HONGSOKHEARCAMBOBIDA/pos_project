export interface ProductUnitPriceRequestCreate {
    product_unit_id: number;
    price_type: string;
    price: number
}

export interface ProductUnitPriceRequestUpdate {
    price_type?: string;
    price?: number
}

export interface ProductUnitPrice {
    id: number
    product_unit_id: number;
    price_type: string;
    price: number    
}