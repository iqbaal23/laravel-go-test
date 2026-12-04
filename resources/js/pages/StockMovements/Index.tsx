import { Link } from '@inertiajs/react';

import Layout from '../../components/Layout';
import Pagination from '../../components/Pagination';
import type { Paginator, StockMovement } from '../../types';

interface Props {
    movements: Paginator<StockMovement>;
}

export default function Index({ movements }: Props) {
    return (
        <Layout title="Pergerakan Stok">
            <div className="mb-4 flex items-center justify-between">
                <p className="text-sm text-gray-500">{movements.total} pergerakan</p>
                <Link
                    href="/stock-movements/create"
                    className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800"
                >
                    Catat Pergerakan
                </Link>
            </div>

            <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-gray-50 text-gray-500">
                        <tr>
                            <th className="px-4 py-3 font-medium">Waktu</th>
                            <th className="px-4 py-3 font-medium">Produk</th>
                            <th className="px-4 py-3 font-medium">Tipe</th>
                            <th className="px-4 py-3 font-medium">Jumlah</th>
                            <th className="px-4 py-3 font-medium">Catatan</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {movements.data.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-4 text-gray-500">
                                    Belum ada pergerakan stok.
                                </td>
                            </tr>
                        )}
                        {movements.data.map((movement) => (
                            <tr key={movement.id}>
                                <td className="px-4 py-2 text-gray-600">
                                    {new Date(movement.created_at).toLocaleString('id-ID')}
                                </td>
                                <td className="px-4 py-2 text-gray-900">
                                    {movement.product?.name ?? '-'}
                                    <span className="ml-2 text-gray-400">{movement.product?.sku}</span>
                                </td>
                                <td className="px-4 py-2">
                                    <span
                                        className={`rounded-md px-2 py-0.5 text-xs font-medium ${
                                            movement.type === 'in'
                                                ? 'bg-green-100 text-green-800'
                                                : 'bg-red-100 text-red-800'
                                        }`}
                                    >
                                        {movement.type === 'in' ? 'Masuk' : 'Keluar'}
                                    </span>
                                </td>
                                <td className="px-4 py-2 font-medium text-gray-900">{movement.quantity}</td>
                                <td className="px-4 py-2 text-gray-600">{movement.note ?? '-'}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <Pagination links={movements.links} />
        </Layout>
    );
}
