import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Layout from '../../components/Layout';
import Pagination from '../../components/Pagination';
import type { Paginator, Product } from '../../types';

interface Props {
    products: Paginator<Product>;
    search: string;
}

function formatRupiah(price: string): string {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 2,
    }).format(Number(price));
}

export default function Index({ products, search }: Props) {
    const { data, setData, get } = useForm({ search });

    function submit(event: FormEvent) {
        event.preventDefault();
        get('/products');
    }

    return (
        <Layout title="Produk">
            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <form onSubmit={submit} className="flex gap-2">
                    <input
                        type="search"
                        value={data.search}
                        onChange={(event) => setData('search', event.target.value)}
                        placeholder="Cari nama atau SKU..."
                        className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none sm:w-64"
                    />
                    <button
                        type="submit"
                        className="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
                    >
                        Cari
                    </button>
                </form>
                <Link
                    href="/products/create"
                    className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800"
                >
                    Tambah Produk
                </Link>
            </div>

            <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-gray-50 text-gray-500">
                        <tr>
                            <th className="px-4 py-3 font-medium">Nama</th>
                            <th className="px-4 py-3 font-medium">SKU</th>
                            <th className="px-4 py-3 font-medium">Kategori</th>
                            <th className="px-4 py-3 font-medium">Harga</th>
                            <th className="px-4 py-3 font-medium">Stok</th>
                            <th className="px-4 py-3 font-medium text-right">Aksi</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {products.data.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-4 py-4 text-gray-500">
                                    Produk tidak ditemukan.
                                </td>
                            </tr>
                        )}
                        {products.data.map((product) => (
                            <tr key={product.id}>
                                <td className="px-4 py-2 text-gray-900">{product.name}</td>
                                <td className="px-4 py-2 text-gray-600">{product.sku}</td>
                                <td className="px-4 py-2 text-gray-600">{product.category?.name ?? '-'}</td>
                                <td className="px-4 py-2 text-gray-600">{formatRupiah(product.price)}</td>
                                <td
                                    className={`px-4 py-2 font-medium ${
                                        product.stock < 10 ? 'text-red-600' : 'text-gray-900'
                                    }`}
                                >
                                    {product.stock}
                                </td>
                                <td className="px-4 py-2 text-right">
                                    <Link
                                        href={`/products/${product.id}/edit`}
                                        className="rounded-md border border-gray-300 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50"
                                    >
                                        Edit
                                    </Link>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <Pagination links={products.links} />
        </Layout>
    );
}
