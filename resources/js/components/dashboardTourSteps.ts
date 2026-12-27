import { can, canAny, type Workspace } from '../types/workspace';

export type DashboardTourStep = {
    key: string;
    target: string;
    title: string;
    text: string;
    instructions: string[];
    art: 'overview' | 'context' | 'settings' | 'team' | 'inventory' | 'actions' | 'account';
    screen: string;
    action: string;
    href?: string;
};

export function dashboardTourSteps(workspace: Workspace): DashboardTourStep[] {
    const base = `/businesses/${workspace.business.id}`;
    const staff = can(workspace, 'staff.manage');
    const roles = can(workspace, 'roles.manage');
    const branches = can(workspace, 'branches.manage');
    const locations = canAny(workspace, 'locations.manage');
    const audit = canAny(workspace, 'audit.view');
    const approvals = [
        'approvals.manage',
        'purchasing.approve',
        'transfers.approve',
        'supplier_returns.approve',
        'inventory.opening.approve',
        'adjustments.approve',
        'counts.reconcile',
        'transfers.resolve_loss',
        'credit.exceptions.approve',
        'credit.writeoff.approve',
    ].some((permission) => canAny(workspace, permission));
    return [
        {
            key: 'overview',
            target: 'dashboard-heading',
            title: 'Start here: your admin dashboard',
            text: 'We’ll point out the real controls, then show the steps for each task. Nothing is changed during this walkthrough.',
            instructions: [
                'Use Next and Back to move around.',
                'Follow the highlighted area on your dashboard.',
                'Use Open page when you are ready to try a task.',
            ],
            art: 'overview',
            screen: 'Your workspace',
            action: 'Needs your attention',
        },
        {
            key: 'business',
            target: 'business-selector',
            title: 'First, choose your business',
            text: 'This selector changes which business you are working in. Always check it before making administrative changes.',
            instructions: [
                'Find the business selector in the top bar.',
                'Choose a business you belong to.',
                'The dashboard reloads with that business’s access and tasks.',
            ],
            art: 'context',
            screen: 'Active business',
            action: workspace.business.name,
        },
        ...(workspace.branches.length
            ? [
                  {
                      key: 'branch',
                      target: 'branch-selector',
                      title: 'Choose the branch you need',
                      text: 'The branch selector narrows branch-specific tasks. It does not grant additional access.',
                      instructions: [
                          'Open the branch selector beside the business.',
                          'Choose a branch, or Accessible branches.',
                          'Business-wide invitation issues remain visible.',
                      ],
                      art: 'context' as const,
                      screen: 'Branch context',
                      action: 'Accessible branches',
                  },
              ]
            : []),
        ...(branches || locations
            ? [
                  {
                      key: 'settings',
                      target: 'settings',
                      title: 'Your settings are here',
                      text: 'Open Settings in the sidebar to manage your business foundation. We have opened the menu for you.',
                      instructions: [
                          'Open Settings in the sidebar.',
                          'Choose the setting you want to manage.',
                          'Each page has its own form and save action.',
                      ],
                      art: 'settings' as const,
                      screen: 'Settings',
                      action: 'Business · Branches · Locations',
                  },
              ]
            : []),
        ...(branches
            ? [
                  {
                      key: 'business-settings',
                      target: 'business-settings',
                      title: 'Update business details',
                      text: 'Business Settings holds your business name and timezone. The currency selected during activation stays fixed.',
                      instructions: [
                          'Go to Settings → Business.',
                          'Edit the name or timezone.',
                          'Select Save settings.',
                      ],
                      art: 'settings' as const,
                      screen: 'Business settings',
                      action: 'Save settings',
                      href: `${base}/settings/business`,
                  },
                  {
                      key: 'branches',
                      target: 'branches',
                      title: 'Add and manage branches',
                      text: 'Give each branch a clear name, unique code and timezone so your team knows where they are working.',
                      instructions: [
                          'Go to Settings → Branches.',
                          'Choose Create branch and enter the details.',
                          'Save, then create an active stock location for that branch.',
                      ],
                      art: 'settings' as const,
                      screen: 'Branches',
                      action: 'Create branch',
                      href: `${base}/settings/branches`,
                  },
              ]
            : []),
        ...(locations
            ? [
                  {
                      key: 'locations',
                      target: 'locations',
                      title: 'Organize stock locations',
                      text: 'A location belongs to a branch and can represent a store, warehouse or bin. This is setup; stock posting comes later.',
                      instructions: [
                          'Go to Settings → Locations.',
                          'Choose Create location and select the branch.',
                          'Enter a name, unique code, type and status, then save.',
                      ],
                      art: 'settings' as const,
                      screen: 'Locations',
                      action: 'Create location',
                      href: `${base}/settings/locations`,
                  },
              ]
            : []),
        ...(staff || roles || audit || approvals
            ? [
                  {
                      key: 'team',
                      target: 'access',
                      title: 'Find your team and access controls',
                      text: 'Users & Access groups the administrative tools your role can use. Unavailable pages are hidden.',
                      instructions: [
                          'Open Users & Access in the sidebar.',
                          'Choose a page from the expanded menu.',
                          'Your role determines the controls available on that page.',
                      ],
                      art: 'team' as const,
                      screen: 'Users & Access',
                      action: 'Your team, safely managed',
                  },
              ]
            : []),
        ...(staff
            ? [
                  {
                      key: 'staff',
                      target: 'staff',
                      title: 'Manage a team member’s access',
                      text: 'Use Staff to change another member’s role, branch scope or membership status. Ownership has a separate protected transfer action.',
                      instructions: [
                          'Go to Users & Access → Staff.',
                          'Choose Manage access beside the member.',
                          'Review role, branch scope and status, give a reason, then save.',
                      ],
                      art: 'team' as const,
                      screen: 'Staff',
                      action: 'Manage access',
                      href: `${base}/access/staff`,
                  },
                  {
                      key: 'invitations',
                      target: 'invitations',
                      title: 'Invite someone to your workspace',
                      text: 'Invitations expire after 48 hours. Resending replaces the old link; cancellation asks for confirmation in a dialog.',
                      instructions: [
                          'Go to Users & Access → Invitations.',
                          'Choose Invite staff, enter their email and assign role/scope.',
                          'Send the invitation; review delivery status and resend if needed.',
                      ],
                      art: 'team' as const,
                      screen: 'Invitations',
                      action: 'Invite staff',
                      href: `${base}/access/invitations`,
                  },
              ]
            : []),
        ...(staff
            ? [
                  {
                      key: 'invitation-recovery',
                      target: 'invitations',
                      title: 'Recover or cancel an invitation',
                      text: 'A failed delivery or expired invitation appears in Pending actions. Always check the intended role and scope before resending.',
                      instructions: [
                          'Open the invitation from Pending actions or Invitations.',
                          'Choose Resend, review access and send a fresh link.',
                          'Or choose Cancel and confirm in the dialog; the old link stops working.',
                      ],
                      art: 'team' as const,
                      screen: 'Invitations',
                      action: 'Resend · Cancel',
                      href: `${base}/access/invitations`,
                  },
              ]
            : []),
        ...(workspace.owner && can(workspace, 'ownership.transfer')
            ? [
                  {
                      key: 'ownership',
                      target: 'staff',
                      title: 'Transfer ownership with care',
                      text: 'Only the current owner can transfer ownership to another active member. This is a live access change, so the walkthrough will never perform it for you.',
                      instructions: [
                          'Open Staff and find the active member.',
                          'Choose Transfer ownership and review the person carefully.',
                          'Provide a reason and submit only when ready; you become an administrator.',
                      ],
                      art: 'team' as const,
                      screen: 'Ownership',
                      action: 'Transfer ownership',
                      href: `${base}/access/staff`,
                  },
              ]
            : []),
        ...(roles
            ? [
                  {
                      key: 'roles',
                      target: 'roles',
                      title: 'Build roles around real responsibilities',
                      text: 'A role is a set of permissions. Assign its business or branch scope when granting the role to a person.',
                      instructions: [
                          'Go to Users & Access → Roles & Permissions.',
                          'Create or edit a role and select its permissions.',
                          'Save the role, then assign it from Staff or Invitations.',
                      ],
                      art: 'team' as const,
                      screen: 'Roles & Permissions',
                      action: 'Create role',
                      href: `${base}/access/roles`,
                  },
              ]
            : []),
        ...(approvals
            ? [
                  {
                      key: 'approvals',
                      target: 'approvals',
                      title: 'Review requests that need a decision',
                      text: 'Approval decisions are live. You cannot decide your own request, and changed policies require a new document revision.',
                      instructions: [
                          'Go to Users & Access → Approvals.',
                          'Choose Review request on a request available to you.',
                          'Review it, choose approve or reject, and record a reason.',
                      ],
                      art: 'actions' as const,
                      screen: 'Approvals',
                      action: 'Review request',
                      href: `${base}/access/approvals`,
                  },
              ]
            : []),
        ...(can(workspace, 'approvals.manage')
            ? [
                  {
                      key: 'approval-policies',
                      target: 'approvals',
                      title: 'Review approval policies',
                      text: 'Approval policies live below the requests list. Thresholds use the business currency’s minor units; independent review safeguards remain enforced.',
                      instructions: [
                          'Open Approvals and scroll to Approval policies.',
                          'Choose Edit policy and review the threshold.',
                          'Save changes; changing a policy makes earlier pending requests stale.',
                      ],
                      art: 'actions' as const,
                      screen: 'Approval policies',
                      action: 'Edit policy',
                      href: `${base}/access/approvals`,
                  },
              ]
            : []),
        ...(audit
            ? [
                  {
                      key: 'audit',
                      target: 'audit',
                      title: 'See who changed what',
                      text: 'Audit history records administrative changes with the actor, reference, reason and details.',
                      instructions: [
                          'Go to Users & Access → Audit.',
                          'Find the operation or reference you need.',
                          'Choose Inspect to read the recorded change.',
                      ],
                      art: 'actions' as const,
                      screen: 'Audit history',
                      action: 'Inspect',
                      href: `${base}/access/audit`,
                  },
              ]
            : []),
        {
            key: 'inventory',
            target: 'inventory',
            title: 'Inventory & Stock is one module',
            text: 'Its child groups keep related stock work together. These screens use live workspace data and permission-controlled stock workflows.',
            instructions: [
                'Open Inventory & Stock in the sidebar.',
                'Expand a group to see its pages.',
                'Create drafts, request independent approval and post from the document screen.',
            ],
            art: 'inventory',
            screen: 'Inventory & Stock',
            action: 'Catalogue · Stock Control',
        },
        {
            key: 'catalogue',
            target: 'catalogue',
            title: 'Find products and tracking',
            text: 'Catalogue contains Products and Lots & Serials. Explore SKU, barcode, product image and traceability layouts here.',
            instructions: [
                'Expand Inventory & Stock → Catalogue.',
                'Open Products or Lots & Serials.',
                'Create products, assign identifiers and attach privately processed images.',
            ],
            art: 'inventory',
            screen: 'Catalogue',
            action: 'Products · Lots & Serials',
            href: '/admin/inventory/products',
        },
        {
            key: 'stock-control',
            target: 'stock-control',
            title: 'Find stock, transfers and stocktaking',
            text: 'Stock Control brings together Stock by Branch, Transfers, Stocktaking and Adjustments. Use these pages to reserve, move, count and reconcile real stock.',
            instructions: [
                'Expand Inventory & Stock → Stock Control.',
                'Choose the stock workflow you want to explore.',
                'Open a document to see its status and the actions allowed by your role.',
            ],
            art: 'inventory',
            screen: 'Stock Control',
            action: 'Stocktaking · Transfers',
            href: '/admin/inventory/stocktaking',
        },
        {
            key: 'procurement',
            target: 'procurement',
            title: 'Find purchasing controls',
            text: 'Procurement connects supplier terms, purchase orders, partial receiving and supplier returns.',
            instructions: [
                'Expand Inventory & Stock → Procurement.',
                'Open Purchasing.',
                'Create an order, obtain independent approval, issue it and record each delivery.',
            ],
            art: 'inventory',
            screen: 'Procurement',
            action: 'Purchasing',
            href: '/admin/inventory/purchasing',
        },
        {
            key: 'insights',
            target: 'insights',
            title: 'Find inventory insights',
            text: 'Insights shows current availability, movement history and branch weighted average valuation.',
            instructions: [
                'Expand Inventory & Stock → Insights.',
                'Open Reports.',
                'Select availability, movement history or valuation. Sales and credit analytics follow in Batch 3.',
            ],
            art: 'inventory',
            screen: 'Insights',
            action: 'Reports',
            href: '/admin/inventory/reports',
        },
        {
            key: 'actions',
            target: 'pending-actions',
            title: 'Keep an eye on this badge',
            text: 'Pending actions counts only tasks your role can resolve: approvals, invitation issues and setup gaps.',
            instructions: [
                'Find Pending actions at the top of the sidebar.',
                'Open it to see the action centre.',
                'Use the category filters, then follow a task’s action link.',
            ],
            art: 'actions',
            screen: 'Pending actions',
            action: 'Review task',
            href: `${base}/actions`,
        },
        {
            key: 'attention',
            target: 'attention',
            title: 'Your next actions are also here',
            text: 'The dashboard shows up to five live tasks alongside your live inventory documents. Resolving a record removes its task.',
            instructions: [
                'Start with Needs your attention on the dashboard.',
                'Choose the action beside a task.',
                'Use View all for the full list; it refreshes while you work.',
            ],
            art: 'actions',
            screen: 'Needs your attention',
            action: 'View all',
            href: `${base}/actions`,
        },
        {
            key: 'account',
            target: 'account',
            title: 'View your profile here',
            text: 'Open your name in the top bar to view your personal profile or sign out. Replay this walkthrough using Dashboard tour in the header.',
            instructions: [
                'Open your account menu in the top-right corner.',
                'Choose View profile to see your account details; only an authorized business owner can edit their own name and phone number.',
                'Choose Sign out when you finish using a shared device.',
            ],
            art: 'account',
            screen: 'Your account',
            action: 'View profile · Sign out',
        },
        {
            key: 'finish',
            target: 'dashboard-heading',
            title: 'You know your way around',
            text: 'Start with Settings when preparing a business, Users & Access when managing your team, and Pending actions for your next administrative task.',
            instructions: [
                'Replay this walkthrough whenever you need a reminder.',
                'Only pages available to your role are included.',
                'Your walkthrough progress is saved for this workspace.',
            ],
            art: 'overview',
            screen: 'Ready when you are',
            action: 'Finish walkthrough',
        },
    ];
}
