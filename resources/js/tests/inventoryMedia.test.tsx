// @vitest-environment jsdom
import { webcrypto, createHash } from 'node:crypto';
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import Media from '../features/inventory/Media';
import ProductImage from '../features/inventory/ProductImage';

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

function imageFile(name = 'photo.png') {
    const bytes = new Uint8Array([1, 2, 3]).buffer;
    const file = new File([bytes], name, { type: 'image/png' });
    Object.defineProperty(file, 'arrayBuffer', { value: async () => bytes });
    return file;
}

function uploadResponse() {
    return { ok: true, redirected: false, json: async () => ({ document_id: '500' }) };
}

it.each([
    ['native Web Crypto', webcrypto],
    ['missing subtle', {}],
    ['missing crypto', undefined],
])('uploads with a valid checksum using %s', async (_, crypto) => {
    vi.stubGlobal('crypto', crypto);
    const send = vi.fn().mockImplementation(uploadResponse);
    vi.stubGlobal('fetch', send);
    const reload = vi.fn();
    render(
        <Media owner={{ id: '100', name: 'Product' }} base="/inventory" data={{}} close={() => {}} reload={reload} />,
    );
    const input = screen.getByLabelText('Upload images') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [imageFile()] } });
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
    const expected = createHash('sha256')
        .update(new Uint8Array([1, 2, 3]))
        .digest('hex');
    expect(JSON.parse(send.mock.calls[0][1].body).checksum).toBe(expected);
    expect(send.mock.calls[1][0]).toBe('/inventory/assets/media/500');
    expect(Array.from(new Uint8Array(send.mock.calls[1][1].body))).toEqual([1, 2, 3]);
    expect(input.value).toBe('');
    expect(screen.getByRole('status').textContent).toContain('1 of 1 images uploaded.');
});

it('uploads all selected files beyond ten and continues after a failed file', async () => {
    vi.stubGlobal('crypto', {});
    let uploads = 0;
    const send = vi.fn().mockImplementation(async (_url, options) => {
        if (options.method === 'PUT' && ++uploads === 2) {
            return { ok: false, json: async () => ({ message: 'Image rejected.' }) };
        }
        return uploadResponse();
    });
    vi.stubGlobal('fetch', send);
    const reload = vi.fn();
    render(
        <Media owner={{ id: '100', name: 'Product' }} base="/inventory" data={{}} close={() => {}} reload={reload} />,
    );
    fireEvent.change(screen.getByLabelText('Upload images'), {
        target: { files: Array.from({ length: 12 }, (_, index) => imageFile(`image-${index}.png`)) },
    });
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
    expect(uploads).toBe(12);
    expect(screen.getByRole('status').textContent).toContain('11 of 12 images uploaded.');
    expect(screen.getByRole('status').textContent).toContain('image-1.png: Image rejected.');
});

it('shows progress and rejects oversized files without starting their upload', async () => {
    vi.stubGlobal('crypto', {});
    let finish!: (response: ReturnType<typeof uploadResponse>) => void;
    const send = vi
        .fn()
        .mockImplementationOnce(
            () =>
                new Promise((resolve) => {
                    finish = resolve;
                }),
        )
        .mockImplementation(uploadResponse);
    vi.stubGlobal('fetch', send);
    const reload = vi.fn();
    render(
        <Media owner={{ id: '100', name: 'Product' }} base="/inventory" data={{}} close={() => {}} reload={reload} />,
    );
    const oversized = imageFile('large.png');
    Object.defineProperty(oversized, 'size', { value: 10 * 1024 * 1024 + 1 });
    fireEvent.change(screen.getByLabelText('Upload images'), { target: { files: [imageFile(), oversized] } });
    await waitFor(() => expect(send).toHaveBeenCalledOnce());
    expect(screen.getByRole('status').textContent).toContain('Uploading 1 of 2: photo.png');
    expect((screen.getByLabelText('Upload images') as HTMLInputElement).disabled).toBe(true);
    finish(uploadResponse());
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
    expect(send).toHaveBeenCalledTimes(2);
    expect(screen.getByRole('status').textContent).toContain('1 of 2 images uploaded.');
    expect(screen.getByRole('status').textContent).toContain('large.png: File exceeds 10 MB');
});

it.each([false, true])('allows 20 gallery images and disables a 21st (variant=%s)', async (variant) => {
    const send = vi.fn().mockImplementation(uploadResponse);
    vi.stubGlobal('fetch', send);
    const media = Array.from({ length: 21 }, (_, index) => ({
        id: String(index + 1),
        document_id: '0',
        status: 'ready',
    }));
    render(
        <Media
            owner={{ id: '100', name: 'Product' }}
            variant={variant}
            base="/inventory"
            data={{ media }}
            close={() => {}}
            reload={() => {}}
        />,
    );
    for (let index = 1; index <= 20; index++) {
        fireEvent.click(screen.getByLabelText(`Include asset ${index} in gallery`));
    }
    const extra = screen.getByLabelText('Include asset 21 in gallery') as HTMLInputElement;
    expect(extra.disabled).toBe(true);
    fireEvent.click(extra);
    expect(screen.getByText('20 / 20 images selected')).toBeDefined();
    fireEvent.click(screen.getByRole('button', { name: 'Save gallery' }));
    await waitFor(() => expect(send).toHaveBeenCalledOnce());
    expect(send.mock.calls[0][0]).toBe(`/inventory/assets/${variant ? 'variant' : 'product'}-gallery/100`);
    expect(JSON.parse(send.mock.calls[0][1].body).images).toHaveLength(20);
});

it('keeps gallery order and descriptions and replaces a removed primary image', async () => {
    const send = vi.fn().mockImplementation(uploadResponse);
    vi.stubGlobal('fetch', send);
    render(
        <Media
            owner={{ id: '100', name: 'Product' }}
            base="/inventory"
            data={{
                media: [
                    { id: '1', status: 'ready' },
                    { id: '2', status: 'ready' },
                ],
                product_media: [
                    { product_id: '100', asset_id: '2', position: 1, alt: 'Second' },
                    { product_id: '100', asset_id: '1', position: 0, alt: 'First', primary: true },
                ],
            }}
            close={() => {}}
            reload={() => {}}
        />,
    );
    expect((screen.getByLabelText('Description for image 1') as HTMLInputElement).value).toBe('First');
    fireEvent.click(screen.getByLabelText('Include asset 1 in gallery'));
    expect((screen.getByRole('radio') as HTMLInputElement).checked).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: 'Save gallery' }));
    await waitFor(() => expect(send).toHaveBeenCalledOnce());
    expect(JSON.parse(send.mock.calls[0][1].body)).toEqual({
        images: [{ asset_id: '2', alt: 'Second' }],
        primary_id: '2',
    });
});

it('shows a neutral placeholder for missing or broken thumbnails and recovers for a new URL', () => {
    const view = render(<ProductImage src="" name="Product" />);
    expect(screen.getByRole('img', { name: 'No image for Product' }).textContent).toBe('No image');
    view.rerender(<ProductImage src="/image/1" name="Product" />);
    const image = screen.getByRole('img', { name: 'Product' }) as HTMLImageElement;
    expect(image.getAttribute('src')).toBe('/image/1');
    fireEvent.error(image);
    expect(screen.getByRole('img', { name: 'No image for Product' })).toBeDefined();
    view.rerender(<ProductImage src="/image/2" name="Product" />);
    expect(screen.getByRole('img', { name: 'Product' }).getAttribute('src')).toBe('/image/2');
});
