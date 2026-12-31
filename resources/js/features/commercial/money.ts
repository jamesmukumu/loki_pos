export function decimalMoney(minor: string, exponent: number): string {
    const amount = BigInt(minor || '0');
    const absolute = amount < 0n ? -amount : amount;
    const factor = 10n ** BigInt(exponent);
    return `${amount < 0n ? '-' : ''}${absolute / factor}${exponent ? `.${String(absolute % factor).padStart(exponent, '0')}` : ''}`;
}
export function minorMoney(amount: string, exponent: number): string {
    const pattern = exponent ? new RegExp(`^\\d+(?:\\.\\d{0,${exponent}})?$`) : /^\d+$/;
    if (!pattern.test(amount)) throw new Error(`Enter a nonnegative amount with up to ${exponent} decimal places.`);
    const [whole, fraction = ''] = amount.split('.');
    return (BigInt(whole) * 10n ** BigInt(exponent) + BigInt(fraction.padEnd(exponent, '0') || '0')).toString();
}
