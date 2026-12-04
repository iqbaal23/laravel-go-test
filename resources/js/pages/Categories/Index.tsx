import { Link, router } from '@inertiajs/react';

import Layout from '../../components/Layout';
import type { Category } from '../../types';

interface Props {
    categories: Category[];
}

export default function Index({ categories }: Props) {
    function destroy(id: number) {
        if (window.confirm('Hapus kategori ini?')) {
            router.delete(`/categories/${id}`);
        }
    }

    return (
        <Layout title="Kategori">
            <div className="mb-4 flex items-center justify-between">
                <p className="text-sm text-gray-500">{categories.length} kategori</p>
                <Link
                    href="/categories/create"
                    className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800"
                >
                    Tambah Kategori
                </Link>
            </div>

            <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-gray-50 text-gray-500">
                        <tr>
                            <th className="px-4 py-3 font-medium">No</th>
                            <th className="px-4 py-3 font-medium">Nama</th>
                            <th className="px-4 py-3 font-medium text-right">Aksi</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {categories.length === 0 && (
                            <tr>
                                <td colSpan={3} className="px-4 py-4 text-gray-500">
                                    Belum ada kategori.
                                </td>
                            </tr>
                        )}
                        {categories.map((category, index) => (
                            <tr key={category.id}>
                                <td className="px-4 py-2 text-gray-500">{index + 1}</td>
                                <td className="px-4 py-2 text-gray-900">{category.name}</td>
                                <td className="px-4 py-2 text-right">
                                    <div className="flex justify-end gap-2">
                                        <Link
                                            href={`/categories/${category.id}/edit`}
                                            className="rounded-md border border-gray-300 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50"
                                        >
                                            Edit
                                        </Link>
                                        <button
                                            type="button"
                                            onClick={() => destroy(category.id)}
                                            className="rounded-md border border-red-300 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
                                        >
                                            Hapus
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
