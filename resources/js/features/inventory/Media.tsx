import { csrfRequest } from '../../components/csrfRequest';
import { useState } from 'react';
import { Dialog } from 'primereact/dialog';
import { request, rows, value, type InventoryData, type Row } from './api';
import { mediaChecksum } from './mediaChecksum';

const galleryLimit = 20;

export default function Media({
    owner,
    variant = false,
    documentId = '0',
    base,
    data,
    close,
    reload,
}: {
    owner: Row;
    variant?: boolean;
    documentId?: string;
    base: string;
    data: InventoryData;
    close: () => void;
    reload: () => void;
}) {
    const evidence = documentId !== '0';
    const bulk = owner.id === '0';
    const original = rows(data, variant ? 'variant_media' : 'product_media').filter(
        (image) => value(image, variant ? 'variant_id' : 'product_id') === value(owner, 'id'),
    );
    const [images, setImages] = useState<{ asset_id: string; alt: string }[]>(
        original
            .sort((a, b) => Number(a.position) - Number(b.position))
            .map((image) => ({ asset_id: value(image, 'asset_id'), alt: value(image, 'alt') })),
    );
    const [primary, setPrimary] = useState(
        value(
            original.find((image) => image.primary),
            'asset_id',
        ),
    );
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('');
    const [kind, setKind] = useState('delivery');
    const assets = rows(data, 'media').filter((asset) => value(asset, 'document_id', '0') === documentId);
    const upload = async (files: FileList | null) => {
        if (!files?.length || busy) return;
        const selected = Array.from(files);
        setBusy(true);
        setMessage('Uploading images…');
        let uploaded = 0;
        const failures: string[] = [];
        try {
            for (const [index, file] of selected.entries()) {
                setMessage(`Uploading ${index + 1} of ${selected.length}: ${file.name}`);
                try {
                    if (file.size > 10 * 1024 * 1024) throw new Error('File exceeds 10 MB.');
                    const bytes = await file.arrayBuffer();
                    const checksum = await mediaChecksum(bytes);
                    const asset = await request(`${base}/assets/media/0`, {
                        size: file.size,
                        checksum,
                        document_id: documentId,
                    });
                    const response = await csrfRequest(`${base}/assets/media/${String(asset.document_id)}`, {
                        method: 'PUT',
                        headers: {
                            Accept: 'application/json',
                            'Content-Type': 'application/octet-stream',
                        },
                        body: bytes,
                    });
                    if (!response.ok) {
                        const result = (await response.json().catch(() => ({}))) as { message?: string };
                        throw new Error(result.message ?? `Upload rejected: ${file.name}`);
                    }
                    uploaded++;
                } catch (error) {
                    failures.push(`${file.name}: ${error instanceof Error ? error.message : 'Upload failed.'}`);
                }
            }
            setMessage(
                [
                    `${uploaded} of ${selected.length} images uploaded.`,
                    uploaded ? 'Images appear after validation and scanning. Refresh to check progress.' : '',
                    ...failures,
                ]
                    .filter(Boolean)
                    .join(' '),
            );
            if (uploaded) reload();
        } finally {
            setBusy(false);
        }
    };
    const save = async (assetId?: string) => {
        if (!evidence && images.length > galleryLimit) {
            setMessage(`Choose up to ${galleryLimit} images per gallery.`);
            return;
        }
        setBusy(true);
        try {
            if (evidence) await request(`${base}/assets/evidence/${documentId}`, { asset_id: assetId, kind });
            else
                await request(`${base}/assets/${variant ? 'variant-gallery' : 'product-gallery'}/${owner.id}`, {
                    images,
                    primary_id: images.some((image) => image.asset_id === primary)
                        ? primary
                        : images[0]?.asset_id || '0',
                });
            setMessage(evidence ? 'Evidence retained with the document.' : 'Gallery saved.');
            reload();
            if (!evidence) close();
        } catch (error) {
            setMessage(error instanceof Error ? error.message : 'Save failed.');
        } finally {
            setBusy(false);
        }
    };
    return (
        <Dialog
            visible
            modal
            header={evidence ? 'Document evidence' : `Images · ${value(owner, 'name')}`}
            style={{ width: 'min(860px,96vw)' }}
            onHide={() => {
                if (!busy) close();
            }}
        >
            <div className="inv-form">
                <p className="inv-muted">
                    Static JPEG, PNG or WebP, up to 10 MB / 25 megapixels each. Images remain private.{' '}
                    {evidence
                        ? 'Document evidence is retained separately from catalogue images.'
                        : `Up to ${galleryLimit} images per gallery. Select images, add descriptions and choose the primary image.`}
                </p>
                <label className="inv-upload">
                    <i className="pi pi-cloud-upload" aria-hidden="true" />
                    <strong>Upload images</strong>
                    <input
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        multiple
                        disabled={busy}
                        onChange={(event) => {
                            void upload(event.target.files);
                            event.target.value = '';
                        }}
                    />
                </label>
                {message && (
                    <p className="inv-notice" role="status">
                        {message}
                    </p>
                )}
                <button type="button" className="inv-link" onClick={reload}>
                    Refresh processing status
                </button>
                {evidence && (
                    <label className="inv-field">
                        <span>Evidence type</span>
                        <select value={kind} onChange={(event) => setKind(event.target.value)}>
                            {['delivery', 'rejection', 'damage', 'count'].map((type) => (
                                <option key={type}>{type}</option>
                            ))}
                        </select>
                    </label>
                )}
                {!evidence && !bulk && (
                    <p className="inv-muted">
                        {images.length} / {galleryLimit} images selected
                    </p>
                )}
                <div className="inv-media-grid">
                    {assets.map((asset) => (
                        <div className="inv-media-card" key={value(asset, 'id')}>
                            {asset.status === 'ready' ? (
                                <img
                                    src={`${base}/assets/media/${asset.id}`}
                                    alt="Uploaded inventory asset"
                                    loading="lazy"
                                />
                            ) : (
                                <div className="inv-media-placeholder">
                                    <i className="pi pi-image" aria-hidden="true" />
                                    <span>{value(asset, 'status')}</span>
                                </div>
                            )}
                            <code className="inv-reference">Asset {value(asset, 'id')}</code>
                            <small>{value(asset, 'error')}</small>
                            {asset.status === 'ready' &&
                                !asset.deleted_at &&
                                !bulk &&
                                (evidence ? (
                                    <button
                                        type="button"
                                        className="admin-button is-secondary"
                                        disabled={busy}
                                        onClick={() => void save(value(asset, 'id'))}
                                    >
                                        Attach evidence
                                    </button>
                                ) : (
                                    <label className="inv-check">
                                        <input
                                            type="checkbox"
                                            aria-label={`Include asset ${value(asset, 'id')} in gallery`}
                                            disabled={
                                                busy ||
                                                (images.length >= galleryLimit &&
                                                    !images.some((image) => image.asset_id === value(asset, 'id')))
                                            }
                                            checked={images.some((image) => image.asset_id === value(asset, 'id'))}
                                            onChange={(event) =>
                                                setImages((current) =>
                                                    event.target.checked
                                                        ? current.length < galleryLimit
                                                            ? [...current, { asset_id: value(asset, 'id'), alt: '' }]
                                                            : current
                                                        : current.filter(
                                                              (image) => image.asset_id !== value(asset, 'id'),
                                                          ),
                                                )
                                            }
                                        />
                                        In gallery
                                    </label>
                                ))}
                            {asset.status === 'deleted' && !evidence && (
                                <button
                                    type="button"
                                    className="inv-link admin-action-positive"
                                    onClick={() =>
                                        void request(`${base}/assets/restorations/${asset.id}`, {})
                                            .then(reload)
                                            .catch((error: unknown) =>
                                                setMessage(error instanceof Error ? error.message : 'Recovery failed.'),
                                            )
                                    }
                                >
                                    Restore within 30 days
                                </button>
                            )}
                        </div>
                    ))}
                </div>
                {!evidence &&
                    images.map((image, index) => (
                        <div className="inv-inline" key={image.asset_id}>
                            <label className="inv-check">
                                <input
                                    type="radio"
                                    name="primary-image"
                                    checked={
                                        (images.some((item) => item.asset_id === primary)
                                            ? primary
                                            : images[0]?.asset_id) === image.asset_id
                                    }
                                    onChange={() => setPrimary(image.asset_id)}
                                />
                                Primary
                            </label>
                            <input
                                aria-label={`Description for image ${index + 1}`}
                                placeholder={`Image ${index + 1} description`}
                                value={image.alt}
                                maxLength={255}
                                onChange={(event) =>
                                    setImages((current) =>
                                        current.map((item) =>
                                            item.asset_id === image.asset_id
                                                ? { ...item, alt: event.target.value }
                                                : item,
                                        ),
                                    )
                                }
                            />
                            <button
                                type="button"
                                className="inv-link"
                                disabled={index === 0}
                                onClick={() =>
                                    setImages((current) => {
                                        const next = [...current];
                                        [next[index - 1], next[index]] = [next[index], next[index - 1]];
                                        return next;
                                    })
                                }
                            >
                                Move up
                            </button>
                        </div>
                    ))}
                <div className="inv-dialog-actions">
                    <button type="button" className="admin-button is-secondary" disabled={busy} onClick={close}>
                        Close
                    </button>
                    {!evidence && !bulk && (
                        <button
                            type="button"
                            className="admin-button admin-action-positive"
                            disabled={busy}
                            onClick={() => void save()}
                        >
                            Save gallery
                        </button>
                    )}
                </div>
            </div>
        </Dialog>
    );
}
