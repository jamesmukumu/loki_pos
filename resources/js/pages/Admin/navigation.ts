import { canAny, type Workspace } from '../../types/workspace';

export const screens = [
    {
        key: 'overview',
        title: 'Dashboard',
        icon: 'th-large',
        path: '/admin',
        subtitle: 'Inventory summary',
    },
    {
        key: 'products',
        title: 'Products',
        icon: 'box',
        path: '/admin/inventory/products',
        subtitle: 'Products, product options and prices',
    },
    {
        key: 'stock',
        title: 'Stock levels',
        icon: 'building',
        path: '/admin/inventory/stock',
        subtitle: 'Stock availability by location',
    },
    {
        key: 'purchasing',
        title: 'Suppliers',
        icon: 'shopping-bag',
        path: '/admin/inventory/purchasing',
        subtitle: 'Purchase orders and receipts',
    },
    {
        key: 'transfers',
        title: 'Transfers',
        icon: 'arrow-right-arrow-left',
        path: '/admin/inventory/transfers',
        subtitle: 'Stock movements between branches',
    },
    {
        key: 'stocktaking',
        title: 'Stock counts',
        icon: 'list-check',
        path: '/admin/inventory/stocktaking',
        subtitle: 'Stock counts and reconciliation',
    },
    {
        key: 'adjustments',
        title: 'Stock corrections',
        icon: 'sliders-h',
        path: '/admin/inventory/adjustments',
        subtitle: 'Corrections, damage and exceptions',
    },
    {
        key: 'tracking',
        title: 'Batches & Serial Numbers',
        icon: 'barcode',
        path: '/admin/inventory/tracking',
        subtitle: 'Batch and serial tracking',
    },
    {
        key: 'sales',
        title: 'Sales',
        icon: 'shopping-cart',
        path: '/admin/inventory/sales',
        subtitle: 'Record sales, supply orders and receive returns.',
    },
    {
        key: 'customers',
        title: 'Customers',
        icon: 'users',
        path: '/admin/inventory/customers',
        subtitle: 'Customer accounts, payments and statements.',
    },
    {
        key: 'supplier-finance',
        title: 'Supplier Payments',
        icon: 'wallet',
        path: '/admin/inventory/supplier-finance',
        subtitle: 'Match invoices and settle supplier balances.',
    },
    {
        key: 'replenishment',
        title: 'Restock',
        icon: 'refresh',
        path: '/admin/inventory/replenishment',
        subtitle: 'See what is running low and prepare orders or transfers.',
    },
    {
        key: 'reports',
        title: 'Reports',
        icon: 'chart-bar',
        path: '/admin/inventory/reports',
        subtitle: 'Inventory reports',
    },
] as const;
export type ScreenKey = (typeof screens)[number]['key'];

export const navigationGroups: { title: string; icon: string; target: string; screens: ScreenKey[] }[] = [
    { title: 'Dashboard', icon: 'th-large', target: 'overview', screens: ['overview'] },
    { title: 'Sales', icon: 'shopping-cart', target: 'sales', screens: ['sales'] },
    { title: 'Products', icon: 'box', target: 'catalogue', screens: ['products', 'tracking'] },
    {
        title: 'Stock',
        icon: 'warehouse',
        target: 'stock-control',
        screens: ['stock', 'transfers', 'stocktaking', 'adjustments'],
    },
    { title: 'Customers', icon: 'users', target: 'customers', screens: ['customers'] },
    {
        title: 'Suppliers',
        icon: 'shopping-bag',
        target: 'procurement',
        screens: ['purchasing', 'supplier-finance', 'replenishment'],
    },
    { title: 'Reports', icon: 'chart-bar', target: 'insights', screens: ['reports'] },
];

const permissions: Partial<Record<ScreenKey, string[]>> = {
    products: ['catalogue.view'],
    tracking: ['inventory.trace.view'],
    stock: ['inventory.view'],
    transfers: ['transfers.view'],
    stocktaking: ['counts.create', 'counts.enter', 'counts.review', 'counts.reconcile'],
    adjustments: ['adjustments.create', 'adjustments.approve', 'adjustments.post', 'inventory.quarantine.manage'],
    purchasing: ['purchasing.view', 'suppliers.view'],
    sales: ['sales.fulfill', 'sales.return'],
    customers: ['credit.view'],
    'supplier-finance': ['supplier_finance.view'],
    replenishment: ['purchasing.view'],
    reports: ['reports.inventory.view', 'reports.sales.view', 'reports.credit.view', 'supplier_finance.view'],
};

export function visibleScreen(workspace: Workspace | undefined, key: ScreenKey) {
    return !permissions[key] || permissions[key].some((permission) => canAny(workspace, permission));
}
