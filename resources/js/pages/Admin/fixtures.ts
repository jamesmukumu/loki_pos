export const screens = [
    {
        key: 'overview',
        title: 'Overview',
        icon: 'th-large',
        path: '/admin',
        subtitle: 'A clearer picture of your inventory. A better next move.',
    },
    {
        key: 'products',
        title: 'Products',
        icon: 'box',
        path: '/admin/inventory/products',
        subtitle: 'Every product, variant and SKU, in one place.',
    },
    {
        key: 'stock',
        title: 'Stock by Branch',
        icon: 'building',
        path: '/admin/inventory/stock',
        subtitle: 'Know what is available, and exactly where it belongs.',
    },
    {
        key: 'purchasing',
        title: 'Purchasing & Suppliers',
        icon: 'shopping-bag',
        path: '/admin/inventory/purchasing',
        subtitle: 'From a supplier order to stock on your shelves.',
    },
    {
        key: 'transfers',
        title: 'Transfers',
        icon: 'arrow-right-arrow-left',
        path: '/admin/inventory/transfers',
        subtitle: 'Keep every branch connected, with every movement accounted for.',
    },
    {
        key: 'stocktaking',
        title: 'Stocktaking',
        icon: 'list-check',
        path: '/admin/inventory/stocktaking',
        subtitle: 'Count with confidence. Keep your records in step with your shelves.',
    },
    {
        key: 'adjustments',
        title: 'Adjustments',
        icon: 'sliders-h',
        path: '/admin/inventory/adjustments',
        subtitle: 'A clear record of corrections, damage and stock exceptions.',
    },
    {
        key: 'tracking',
        title: 'Lots & Serials',
        icon: 'barcode',
        path: '/admin/inventory/tracking',
        subtitle: 'Follow each batch and individual unit through your business.',
    },
    {
        key: 'reports',
        title: 'Reports',
        icon: 'chart-bar',
        path: '/admin/inventory/reports',
        subtitle: 'Turn stock visibility into a better next decision.',
    },
] as const;
export type ScreenKey = (typeof screens)[number]['key'];
export const branches = ['All branches', 'Nairobi · CBD', 'Westlands', 'Main Warehouse'];
export type Product = {
    id: string;
    name: string;
    variant: string;
    sku: string;
    category: string;
    icon: string;
    tone: string;
    onHand: number;
    reserved: number;
    unavailable: number;
    transit: number;
    status: string;
    price: string;
    cost: string;
    supplier: string;
};
export const products: Product[] = [
    {
        id: '1',
        name: 'Everyday cotton tee',
        variant: 'Sage / Medium',
        sku: 'TEE-SGE-M',
        category: 'Apparel',
        icon: 'tag',
        tone: 'sage',
        onHand: 84,
        reserved: 8,
        unavailable: 0,
        transit: 12,
        status: 'In stock',
        price: '1,800',
        cost: '850',
        supplier: 'Thread & Co.',
    },
    {
        id: '2',
        name: 'Ceramic coffee mug',
        variant: 'Sand / 350 ml',
        sku: 'MUG-SND-350',
        category: 'Home & Living',
        icon: 'coffee',
        tone: 'sand',
        onHand: 8,
        reserved: 2,
        unavailable: 0,
        transit: 24,
        status: 'Low stock',
        price: '950',
        cost: '420',
        supplier: 'Everyday Goods',
    },
    {
        id: '3',
        name: 'Arabica coffee beans',
        variant: 'House blend / 500 g',
        sku: 'COF-HSE-500',
        category: 'Food & Beverage',
        icon: 'shopping-bag',
        tone: 'rose',
        onHand: 42,
        reserved: 4,
        unavailable: 6,
        transit: 0,
        status: 'Expiring soon',
        price: '1,250',
        cost: '680',
        supplier: 'Highland Roasters',
    },
    {
        id: '4',
        name: 'Canvas carry tote',
        variant: 'Natural / Standard',
        sku: 'BAG-NAT-STD',
        category: 'Accessories',
        icon: 'briefcase',
        tone: 'lavender',
        onHand: 0,
        reserved: 0,
        unavailable: 0,
        transit: 18,
        status: 'Out of stock',
        price: '1,450',
        cost: '620',
        supplier: 'Thread & Co.',
    },
    {
        id: '5',
        name: 'Wireless headphones',
        variant: 'Charcoal / WH-20',
        sku: 'AUD-CHR-020',
        category: 'Electronics',
        icon: 'headphones',
        tone: 'slate',
        onHand: 16,
        reserved: 2,
        unavailable: 3,
        transit: 0,
        status: 'Quarantined',
        price: '6,500',
        cost: '3,200',
        supplier: 'Circuit Supply',
    },
    {
        id: '6',
        name: 'Insulated water bottle',
        variant: 'Ocean / 750 ml',
        sku: 'BTL-OCN-750',
        category: 'Home & Living',
        icon: 'sparkles',
        tone: 'blue',
        onHand: 36,
        reserved: 3,
        unavailable: 0,
        transit: 0,
        status: 'In stock',
        price: '2,200',
        cost: '980',
        supplier: 'Everyday Goods',
    },
];
export const movements = [
    {
        ref: 'GRN-0048',
        product: products[0],
        branch: 'Nairobi · CBD',
        type: 'Purchase receipt',
        quantity: '+24',
        time: 'Today, 10:42',
        status: 'Received',
    },
    {
        ref: 'TRF-0019',
        product: products[1],
        branch: 'Westlands',
        type: 'Branch transfer',
        quantity: '−12',
        time: 'Today, 09:18',
        status: 'In transit',
    },
    {
        ref: 'ADJ-0007',
        product: products[4],
        branch: 'Nairobi · CBD',
        type: 'Quality inspection',
        quantity: '3 held',
        time: 'Yesterday, 16:30',
        status: 'Quarantined',
    },
    {
        ref: 'CNT-0012',
        product: products[5],
        branch: 'Main Warehouse',
        type: 'Stocktake',
        quantity: '+2',
        time: 'Yesterday, 14:05',
        status: 'Reconciled',
    },
];
export const purchaseOrders = [
    ['PO-0048', 'Thread & Co.', 'Nairobi · CBD', '24 units', 'KES 20,400', 'Received'],
    ['PO-0049', 'Everyday Goods', 'Westlands', '48 units', 'KES 20,160', 'Partially received'],
    ['PO-0050', 'Highland Roasters', 'Main Warehouse', '60 units', 'KES 40,800', 'Awaiting approval'],
];
export const suppliers = [
    ['Thread & Co.', 'Apparel & accessories', 'Grace Wanjiru', '7 days', 'Active'],
    ['Everyday Goods', 'Home & Living', 'Daniel Otieno', '5 days', 'Active'],
    ['Highland Roasters', 'Food & Beverage', 'Faith Njeri', '3 days', 'Active'],
    ['Circuit Supply', 'Electronics', 'James Mwangi', '10 days', 'Active'],
];
export const transfers = [
    ['TRF-0019', 'Main Warehouse', 'Westlands', 'Ceramic coffee mug', '12 units', 'In transit'],
    ['TRF-0020', 'Main Warehouse', 'Nairobi · CBD', 'Canvas carry tote', '18 units', 'Awaiting approval'],
    ['TRF-0018', 'Nairobi · CBD', 'Westlands', 'Everyday cotton tee', '12 units', 'Received'],
];
export const counts = [
    ['CNT-0014', 'Nairobi · CBD', 'Full stocktake', 'Amina Hassan', 'Counting'],
    ['CNT-0013', 'Westlands', 'Home & Living', 'Brian Otieno', 'Awaiting review'],
    ['CNT-0012', 'Main Warehouse', 'Cycle count', 'Faith Njeri', 'Reconciled'],
];
export const adjustments = [
    ['ADJ-0007', 'Wireless headphones', 'Nairobi · CBD', 'Quality inspection', '3 held', 'Quarantined'],
    ['ADJ-0006', 'Ceramic coffee mug', 'Westlands', 'Damage', '−2', 'Awaiting approval'],
    ['ADJ-0005', 'Insulated water bottle', 'Main Warehouse', 'Count correction', '+2', 'Posted'],
];
export const lots = [
    ['LOT-COF-024', 'Arabica coffee beans', 'Nairobi · CBD', '36 units', '15 Jan 2027', 'Expiring soon'],
    ['LOT-COF-025', 'Arabica coffee beans', 'Main Warehouse', '60 units', '30 Jun 2027', 'Available'],
];
export const serials = [
    ['WH20-000184', 'Wireless headphones', 'Nairobi · CBD', 'GRN-0046', 'Available'],
    ['WH20-000185', 'Wireless headphones', 'Nairobi · CBD', 'GRN-0046', 'Quarantined'],
];
