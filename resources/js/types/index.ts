export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Category {
    id: number;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface Product {
    id: number;
    name: string;
    sku: string;
    category_id: number;
    price: string;
    stock: number;
    created_at: string;
    updated_at: string;
    category?: Category;
}

export interface StockMovement {
    id: number;
    product_id: number;
    type: 'in' | 'out';
    quantity: number;
    note: string | null;
    created_at: string;
    updated_at: string;
    product?: Product;
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page: number | null;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    first_page_url: string;
    from: number | null;
    last_page: number;
    last_page_url: string;
    links: PaginationLink[];
    next_page_url: string | null;
    path: string;
    per_page: number;
    prev_page_url: string | null;
    to: number | null;
    total: number;
}
