import { Link } from '@inertiajs/react';
import { navigationGroups, screens, visibleScreen } from '../pages/Admin/navigation';
import type { Workspace } from '../types/workspace';

export default function SectionNavigation({ url, workspace }: { url: string; workspace?: Workspace }) {
    const path = url.split('?')[0];
    const group = navigationGroups.find((group) =>
        screens.some((screen) => group.screens.includes(screen.key) && screen.path === path),
    );
    if (!group || group.screens.length < 2) return null;
    return (
        <nav className="admin-section-nav" aria-label={`${group.title} sections`}>
            {screens
                .filter((screen) => group.screens.includes(screen.key) && visibleScreen(workspace, screen.key))
                .map((screen) => (
                    <Link key={screen.key} href={screen.path} aria-current={screen.path === path ? 'page' : undefined}>
                        {screen.key === 'purchasing' ? 'Suppliers & orders' : screen.title}
                    </Link>
                ))}
        </nav>
    );
}
