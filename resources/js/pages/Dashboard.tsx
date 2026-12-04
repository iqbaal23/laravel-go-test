import Layout from '../components/Layout';
import type { Product } from '../types';

interface Props {
    stats: {
        totalProducts: number;
        totalCategories: number;
        totalStock: number;
        lowStockCount: number;
    };
    lowStock: Product[];
}

const cards = (stats: Props['stats']) => [
    { label: 'Total Produk', value: stats.totalProducts },
    { label: 'Total Kategori', value: stats.totalCategories },
    { label: 'Total Stok', value: stats.totalStock },
    { label: 'Stok Kurang dari 10', value: stats.lowStockCount },
];

export default function Dashboard({ stats, lowStock }: Props) {
    return (
        <Layout title="Dashboard">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                {cards(stats).map((card) => (
                    <div key={card.label} className="rounded-lg border border-gray-200 bg-white p-4">
                        <p className="text-sm text-gray-500">{card.label}</p>
                        <p className="mt-1 text-2xl font-semibold text-gray-900">{card.value}</p>
                    </div>
                ))}
            </div>

            <div className="mt-6 rounded-lg border border-gray-200 bg-white">
                <div className="border-b border-gray-200 px-4 py-3">
                    <h2 className="text-sm font-semibold text-gray-900">Produk dengan Stok Kurang dari 10</h2>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="bg-gray-50 text-gray-500">
                            <tr>
                                <th className="px-4 py-2 font-medium">Nama</th>
                                <th className="px-4 py-2 font-medium">SKU</th>
                                <th className="px-4 py-2 font-medium">Kategori</th>
                                <th className="px-4 py-2 font-medium">Stok</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {lowStock.length === 0 && (
                                <tr>
                                    <td colSpan={4} className="px-4 py-4 text-gray-500">
                                        Tidak ada produk dengan stok kurang dari 10.
                                    </td>
                                </tr>
                            )}
                            {lowStock.map((product) => (
                                <tr key={product.id}>
                                    <td className="px-4 py-2 text-gray-900">{product.name}</td>
                                    <td className="px-4 py-2 text-gray-600">{product.sku}</td>
                                    <td className="px-4 py-2 text-gray-600">{product.category?.name ?? '-'}</td>
                                    <td className="px-4 py-2 font-medium text-red-600">{product.stock}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </div>
        </Layout>
    );
}
