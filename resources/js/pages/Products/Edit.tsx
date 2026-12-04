import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Layout from '../../components/Layout';
import type { Category, Product } from '../../types';

interface Props {
    product: Product;
    categories: Category[];
}

export default function Edit({ product, categories }: Props) {
    const { data, setData, put, processing, errors } = useForm({
        name: product.name,
        sku: product.sku,
        category_id: String(product.category_id),
        price: product.price,
        stock: String(product.stock),
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        put(`/products/${product.id}`);
    }

    return (
        <Layout title="Edit Produk">
            <div className="max-w-lg rounded-lg border border-gray-200 bg-white p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <div>
                        <label htmlFor="name" className="mb-1 block text-sm font-medium text-gray-700">
                            Nama Produk
                        </label>
                        <input
                            id="name"
                            type="text"
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                        />
                        {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                    </div>

                    <div>
                        <label htmlFor="sku" className="mb-1 block text-sm font-medium text-gray-700">
                            SKU
                        </label>
                        <input
                            id="sku"
                            type="text"
                            value={data.sku}
                            onChange={(event) => setData('sku', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                        />
                        {errors.sku && <p className="mt-1 text-sm text-red-600">{errors.sku}</p>}
                    </div>

                    <div>
                        <label htmlFor="category_id" className="mb-1 block text-sm font-medium text-gray-700">
                            Kategori
                        </label>
                        <select
                            id="category_id"
                            value={data.category_id}
                            onChange={(event) => setData('category_id', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                        >
                            <option value="">Pilih kategori</option>
                            {categories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.name}
                                </option>
                            ))}
                        </select>
                        {errors.category_id && <p className="mt-1 text-sm text-red-600">{errors.category_id}</p>}
                    </div>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <div>
                            <label htmlFor="price" className="mb-1 block text-sm font-medium text-gray-700">
                                Harga
                            </label>
                            <input
                                id="price"
                                type="number"
                                step="0.01"
                                min="0"
                                value={data.price}
                                onChange={(event) => setData('price', event.target.value)}
                                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                            />
                            {errors.price && <p className="mt-1 text-sm text-red-600">{errors.price}</p>}
                        </div>
                        <div>
                            <label htmlFor="stock" className="mb-1 block text-sm font-medium text-gray-700">
                                Stok
                            </label>
                            <input
                                id="stock"
                                type="number"
                                min="0"
                                value={data.stock}
                                onChange={(event) => setData('stock', event.target.value)}
                                className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                            />
                            {errors.stock && <p className="mt-1 text-sm text-red-600">{errors.stock}</p>}
                        </div>
                    </div>

                    <div className="flex gap-2">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 disabled:opacity-50"
                        >
                            Simpan
                        </button>
                        <Link
                            href="/products"
                            className="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
                        >
                            Batal
                        </Link>
                    </div>
                </form>
            </div>
        </Layout>
    );
}
