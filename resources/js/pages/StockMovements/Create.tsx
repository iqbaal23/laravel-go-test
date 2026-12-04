import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Layout from '../../components/Layout';
import type { Product } from '../../types';

interface Props {
    products: Product[];
}

export default function Create({ products }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        product_id: '',
        type: 'in',
        quantity: '',
        note: '',
    });

    const selected = products.find((product) => String(product.id) === data.product_id);

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/stock-movements');
    }

    return (
        <Layout title="Catat Pergerakan Stok">
            <div className="max-w-lg rounded-lg border border-gray-200 bg-white p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <div>
                        <label htmlFor="product_id" className="mb-1 block text-sm font-medium text-gray-700">
                            Produk
                        </label>
                        <select
                            id="product_id"
                            value={data.product_id}
                            onChange={(event) => setData('product_id', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                        >
                            <option value="">Pilih produk</option>
                            {products.map((product) => (
                                <option key={product.id} value={product.id}>
                                    {product.name} ({product.sku})
                                </option>
                            ))}
                        </select>
                        {errors.product_id && <p className="mt-1 text-sm text-red-600">{errors.product_id}</p>}
                        {selected && <p className="mt-1 text-sm text-gray-500">Stok saat ini: {selected.stock}</p>}
                    </div>

                    <div>
                        <span className="mb-1 block text-sm font-medium text-gray-700">Tipe</span>
                        <div className="flex gap-4">
                            <label className="flex items-center gap-2 text-sm text-gray-700">
                                <input
                                    type="radio"
                                    name="type"
                                    value="in"
                                    checked={data.type === 'in'}
                                    onChange={(event) => setData('type', event.target.value)}
                                    className="h-4 w-4 border-gray-300"
                                />
                                Stock In (Masuk)
                            </label>
                            <label className="flex items-center gap-2 text-sm text-gray-700">
                                <input
                                    type="radio"
                                    name="type"
                                    value="out"
                                    checked={data.type === 'out'}
                                    onChange={(event) => setData('type', event.target.value)}
                                    className="h-4 w-4 border-gray-300"
                                />
                                Stock Out (Keluar)
                            </label>
                        </div>
                        {errors.type && <p className="mt-1 text-sm text-red-600">{errors.type}</p>}
                    </div>

                    <div>
                        <label htmlFor="quantity" className="mb-1 block text-sm font-medium text-gray-700">
                            Jumlah
                        </label>
                        <input
                            id="quantity"
                            type="number"
                            min="1"
                            value={data.quantity}
                            onChange={(event) => setData('quantity', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                        />
                        {errors.quantity && <p className="mt-1 text-sm text-red-600">{errors.quantity}</p>}
                    </div>

                    <div>
                        <label htmlFor="note" className="mb-1 block text-sm font-medium text-gray-700">
                            Catatan
                        </label>
                        <textarea
                            id="note"
                            rows={3}
                            value={data.note}
                            onChange={(event) => setData('note', event.target.value)}
                            className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
                            placeholder="Opsional"
                        />
                        {errors.note && <p className="mt-1 text-sm text-red-600">{errors.note}</p>}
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
                            href="/stock-movements"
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
