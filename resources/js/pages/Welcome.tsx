import { Head } from '@inertiajs/react';
import ActionLink from '../components/ui/ActionLink';
import { useState } from 'react';
import MarketingIcon from '../components/MarketingIcon';
import MarketingLayout from '../layouts/MarketingLayout';
import type { AuthUser } from '../types/auth';

interface Plan {
    id: number;
    name: string;
    description: string;
    inclusions: string[];
    exclusions: string[];
    currency: string;
    annualListPrice: number | null;
    annualPayable: number | null;
    discountPercentage: number;
}

const audiences: Record<string, string> = {
    'Free Plan': 'For a small shop trying POS',
    Bronze: 'For one shop with a growing team',
    Gold: 'For businesses with multiple branches',
};

function ShopIcon({ tier }: { tier: string }) {
    return (
        <svg
            width="48"
            height="48"
            viewBox="0 0 48 48"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinejoin="round"
            aria-hidden="true"
        >
            {tier === 'Gold' ? (
                <>
                    <path d="M4 40V17h17v23m6 0V7h17v33M2 40h44M9 23h6m-6 6h6m17-16h7m-7 7h7m-7 7h7" />
                    <path d="M12 40v-6m24 6v-7" />
                </>
            ) : tier === 'Bronze' ? (
                <>
                    <path d="M6 21 10 9h28l4 12M8 23v17h32V23M6 21q4 8 9 0 4 8 9 0 4 8 9 0 5 8 9 0M15 21l2-12m7 12V9m9 12L31 9M14 30h8v10m5-11h7v5h-7z" />
                </>
            ) : (
                <>
                    <path d="m7 17 5-8h24l5 8v5H7zM12 23v15m24-15v15M8 38h32v4H8zM17 28h8v9h-8z" />
                </>
            )}
        </svg>
    );
}

const comparison = [
    ['M-Pesa payment recording', /M-Pesa payment recording|Till\/Paybill/i],
    ['Automated M-Pesa reconciliation', /STK Push/i],
    ['Card payments', /card payment support/i],
    ['Receipt printers and barcode scanners', /receipt printers and barcode scanners/i],
    ['Custom domain', /custom .*domain/i],
    ['AI sales insights', /AI-assisted sales/i],
    ['Multi-branch reporting', /multi-branch sales/i],
    ['Inter-branch stock transfers', /inter-branch stock transfers/i],
    ['AI forecasting', /AI forecasting/i],
] as const;

function Comparison({ plans }: { plans: Plan[] }) {
    const [query, setQuery] = useState('');
    const rows = comparison.filter(([name]) => name.toLowerCase().includes(query.trim().toLowerCase()));
    function includes(plan: Plan, pattern: RegExp, seen = new Set<number>()): boolean {
        if (seen.has(plan.id)) return false;
        seen.add(plan.id);
        if (plan.inclusions.some((item) => pattern.test(item))) return true;
        const parent = plans.find(
            (p) =>
                p.id !== plan.id &&
                plan.inclusions.some(
                    (item) =>
                        item.startsWith('Everything in ' + p.name) ||
                        item.startsWith('All core ' + p.name + ' features'),
                ),
        );
        return !!parent && includes(parent, pattern, seen);
    }
    return (
        <section className="plan-comparison" aria-labelledby="compare-heading">
            <h2 id="compare-heading">Compare plans</h2>
            <input
                type="search"
                aria-label="Search features"
                placeholder="Search features"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
            />
            <div className="comparison-scroll" tabIndex={0} role="region" aria-label="Plan comparison table">
                <table>
                    <thead>
                        <tr>
                            <th scope="col">Feature</th>
                            {plans.map((p) => (
                                <th scope="col" key={p.id}>
                                    {p.name}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map(([name, pattern]) => (
                            <tr key={name}>
                                <th scope="row">{name}</th>
                                {plans.map((p) => {
                                    const available = includes(p, pattern);
                                    return (
                                        <td key={p.id}>
                                            <MarketingIcon name={available ? 'check' : 'minus'} />
                                            <span className="sr-only">{available ? 'Included' : 'Not listed'}</span>
                                        </td>
                                    );
                                })}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            {rows.length === 0 && <p role="status">No matching features.</p>}
        </section>
    );
}

function PlanCard({ plan }: { plan: Plan }) {
    const free = plan.annualListPrice === null || plan.annualListPrice === 0;
    const money = (value: number) =>
        new Intl.NumberFormat('en-KE', {
            style: 'currency',
            currency: plan.currency,
            currencyDisplay: 'code',
            maximumFractionDigits: 0,
        }).format(value);
    const highlights = plan.inclusions.slice(0, 6);
    const remaining = plan.inclusions.slice(6);
    return (
        <article className={`pricing-card${plan.name === 'Bronze' ? ' pricing-card-featured' : ''}`}>
            <ShopIcon tier={plan.name} />
            <h2>{plan.name}</h2>
            <p className="pricing-tagline">{audiences[plan.name] ?? plan.description}</p>
            <div className="pricing-amount">
                <strong>{plan.annualPayable === null && !free ? 'Contact us' : money(plan.annualPayable ?? 0)}</strong>
                {!free && plan.annualPayable !== null && <span>/ year</span>}
            </div>
            <div className="pricing-billing">
                {free ? (
                    <span>Free for two months. No subscription payment.</span>
                ) : (
                    <>
                        {plan.discountPercentage > 0 && plan.annualListPrice !== null && (
                            <span>
                                <s>{money(plan.annualListPrice)}</s>
                                <span className="pricing-saving">Save {plan.discountPercentage}%</span>
                            </span>
                        )}
                        <span>Billed annually, upfront.</span>
                    </>
                )}
            </div>
            <ActionLink href="/register" className="pricing-action">
                {free ? 'Start your free trial' : 'Get started'}
                <MarketingIcon name="arrow" />
            </ActionLink>
            <div className="pricing-features">
                <p className="pricing-features-heading">
                    {free
                        ? 'Your starting point'
                        : plan.name === 'Gold'
                          ? 'Everything in Bronze, and more'
                          : 'Built for your everyday'}
                </p>
                <ul>
                    {highlights.map((feature) => (
                        <li key={feature}>
                            <MarketingIcon name="check" />
                            <span>{feature}</span>
                        </li>
                    ))}
                </ul>
                {(remaining.length > 0 || plan.exclusions.length > 0) && (
                    <details>
                        <summary>
                            View all features <span aria-hidden="true">+</span>
                        </summary>
                        {remaining.length > 0 && (
                            <ul>
                                {remaining.map((feature) => (
                                    <li key={feature}>
                                        <MarketingIcon name="check" />
                                        <span>{feature}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {plan.exclusions.length > 0 && (
                            <>
                                <h3>Plan limitations</h3>
                                <ul className="pricing-limitations">
                                    {plan.exclusions.map((feature) => (
                                        <li key={feature}>
                                            <MarketingIcon name="minus" />
                                            <span>{feature}</span>
                                        </li>
                                    ))}
                                </ul>
                            </>
                        )}
                    </details>
                )}
            </div>
        </article>
    );
}

export default function Welcome({ plans, auth }: { plans: Plan[]; auth: { user: AuthUser | null } }) {
    return (
        <MarketingLayout user={auth.user}>
            <Head title="Plans & pricing — Loki POS" />
            <section id="pricing" className="pricing-section" aria-labelledby="pricing-title">
                <header className="pricing-intro">
                    <h1 id="pricing-title">Plans &amp; pricing</h1>
                    <p>Choose the annual plan that fits your business.</p>
                </header>
                {plans.length > 0 ? (
                    <div className="pricing-grid">
                        {plans.map((plan) => (
                            <PlanCard key={plan.id} plan={plan} />
                        ))}
                    </div>
                ) : (
                    <div className="pricing-empty" role="status">
                        <h2>Our plans are on their way.</h2>
                        <p>Please check back soon for pricing and availability.</p>
                    </div>
                )}
                <p className="pricing-note">
                    All packages require an active internet connection. Hardware and payment-provider fees are separate.
                </p>
                {plans.length > 0 && <Comparison plans={plans} />}
            </section>
            <section id="businesses" className="pricing-businesses" aria-labelledby="businesses-title">
                <h2 id="businesses-title">Businesses we serve</h2>
                <p>
                    Supermarkets & minimarts <span>·</span> Car washes <span>·</span> Wines & spirits <span>·</span>{' '}
                    Boutiques <span>·</span> General retail
                </p>
            </section>
        </MarketingLayout>
    );
}
