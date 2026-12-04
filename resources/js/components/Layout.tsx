import { Link, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

const navigation = [
    { href: '/dashboard', label: 'Dashboard' },
    { href: '/categories', label: 'Kategori' },
    { href: '/products', label: 'Produk' },
    { href: '/stock-movements', label: 'Pergerakan Stok' },
];

function isActive(pathname: string, href: string): boolean {
    return pathname === href || pathname.startsWith(href + '/');
}

function NavigationLinks({ pathname, onNavigate }: { pathname: string; onNavigate?: () => void }) {
    return (
        <nav className="flex flex-col gap-1 p-3">
            {navigation.map((item) => (
                <Link
                    key={item.href}
                    href={item.href}
                    onClick={onNavigate}
                    className={`rounded-md px-3 py-2 text-sm ${
                        isActive(pathname, item.href) ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'
                    }`}
                >
                    {item.label}
                </Link>
            ))}
        </nav>
    );
}

export default function Layout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage();
    const pathname = page.url.split('?')[0];
    const user = page.props.auth.user;
    const { toast, error } = page.flash ?? {};
    const [menuOpen, setMenuOpen] = useState(false);

    return (
        <div className="min-h-screen bg-gray-100">
            <div className="flex min-h-screen">
                <aside className="hidden w-64 shrink-0 flex-col border-r border-gray-200 bg-white lg:flex">
                    <div className="flex h-14 items-center border-b border-gray-200 px-4">
                        <span className="text-sm font-semibold text-gray-900">{page.props.name}</span>
                    </div>
                    <NavigationLinks pathname={pathname} />
                </aside>

                <div className="flex min-w-0 flex-1 flex-col">
                    <header className="flex h-14 items-center justify-between border-b border-gray-200 bg-white px-4">
                        <div className="flex items-center gap-3">
                            <button
                                type="button"
                                className="rounded-md border border-gray-300 px-2 py-1 text-sm text-gray-700 lg:hidden"
                                onClick={() => setMenuOpen((open) => !open)}
                            >
                                Menu
                            </button>
                            <h1 className="text-sm font-semibold text-gray-900">{title}</h1>
                        </div>
                        <div className="flex items-center gap-4">
                            <span className="hidden text-sm text-gray-600 sm:inline">{user?.name}</span>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-gray-300 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50"
                            >
                                Keluar
                            </Link>
                        </div>
                    </header>

                    {menuOpen && (
                        <div className="border-b border-gray-200 bg-white lg:hidden">
                            <NavigationLinks pathname={pathname} onNavigate={() => setMenuOpen(false)} />
                        </div>
                    )}

                    <main className="flex-1 p-4 lg:p-6">
                        {typeof toast === 'string' && (
                            <div className="mb-4 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                                {toast}
                            </div>
                        )}
                        {typeof error === 'string' && (
                            <div className="mb-4 rounded-md border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
                                {error}
                            </div>
                        )}
                        {children}
                    </main>
                </div>
            </div>
        </div>
    );
}
