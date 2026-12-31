import { describe, expect, it } from 'vitest';
import { decimalMoney, minorMoney } from '../features/commercial/money';
describe('commercial amounts', () => {
    it('preserves amounts beyond JavaScript number precision', () => {
        expect(minorMoney('90071992547409.93', 2)).toBe('9007199254740993');
        expect(decimalMoney('9007199254740993', 2)).toBe('90071992547409.93');
    });
    it('handles zero-decimal currencies and rejects unsupported precision', () => {
        expect(minorMoney('1200', 0)).toBe('1200');
        expect(() => minorMoney('1.001', 2)).toThrow();
        expect(() => minorMoney('1.5', 0)).toThrow();
        expect(() => minorMoney('-1', 2)).toThrow();
    });
});
