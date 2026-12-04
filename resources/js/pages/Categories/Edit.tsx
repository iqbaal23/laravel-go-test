import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import Layout from '../../components/Layout';
import type { Category } from '../../types';

interface Props {
    category: Category;
}

export default function Edit({ category }: Props) {
    const { data, setData, put, processing, errors } = useForm({ name: category.name });

    function submit(event: FormEvent) {
        event.preventDefault();
        put(`/categories/${category.id}`);
    }

    return (
        <Layout title="Edit Kategori">
            <div className="max-w-lg rounded-lg border border-gray-200 bg-white p-6">
                <form onSubmit={submit} className="flex flex-col gap-4">
                    <div>
                        <label htmlFor="name" className="mb-1 block text-sm font-medium text-gray-700">
                            Nama Kategori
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

                    <div className="flex gap-2">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800 disabled:opacity-50"
                        >
                            Simpan
                        </button>
                        <Link
                            href="/categories"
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
