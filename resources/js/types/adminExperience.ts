export type PendingAction = {
    key: string;
    category: 'invitations' | 'approvals' | 'setup' | 'inventory';
    title: string;
    description: string;
    branch_id: string;
    branch_name: string;
    created_at: string;
    href: string;
    label: string;
    severity: 'danger' | 'attention';
};

export type ActionSummary = {
    total: number;
    counts: Record<string, number>;
    items: PendingAction[];
    page: number;
    has_more: boolean;
    generated_at: string;
};

export type GuideProgress = {
    guide_key: string;
    version: number;
    step_key: string;
    status: 'new' | 'in_progress' | 'skipped' | 'completed';
};
