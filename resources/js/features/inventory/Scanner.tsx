import { useEffect, useRef, useState } from 'react';
import { request, type Row } from './api';

type CameraDetector = { detect(source: HTMLVideoElement): Promise<{ rawValue: string }[]> };
type DetectorWindow = Window & { BarcodeDetector?: new (options: { formats: string[] }) => CameraDetector };
export default function Scanner({
    base,
    branch,
    context = 'lookup',
    documentId = '0',
    onScan,
}: {
    base: string;
    branch: string;
    context?: string;
    documentId?: string;
    onScan: (result: Row) => void;
}) {
    const [code, setCode] = useState('');
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('Scan with a keyboard scanner, or enter a barcode / Product code.');
    const [camera, setCamera] = useState(false);
    const video = useRef<HTMLVideoElement>(null);
    const stream = useRef<MediaStream | null>(null);
    const submit = async (raw: string) => {
        if (busy || !raw) return;
        setBusy(true);
        try {
            const result = await request(`${base}/scans`, {
                raw_code: raw,
                context,
                document_id: documentId,
                branch_id: branch || '0',
            });
            onScan(result as Row);
            setCode('');
            setMessage(
                `Found ${String(result.name)} · ${String(result.sku)}. Check quantity and tracking before saving.`,
            );
        } catch (error) {
            setMessage(error instanceof Error ? error.message : 'Scan failed. Try manual entry.');
        } finally {
            setBusy(false);
        }
    };
    useEffect(() => {
        if (!camera) return;
        let stopped = false;
        let timer: ReturnType<typeof setTimeout>;
        const start = async () => {
            const Detector = (window as DetectorWindow).BarcodeDetector;
            if (!Detector) {
                setMessage('Camera scanning is unavailable in this browser. Use a keyboard scanner or manual entry.');
                setCamera(false);
                return;
            }
            try {
                const media = await navigator.mediaDevices.getUserMedia({
                    video: { facingMode: 'environment' },
                    audio: false,
                });
                if (stopped) {
                    media.getTracks().forEach((track) => track.stop());
                    return;
                }
                stream.current = media;
                if (video.current) {
                    video.current.srcObject = media;
                    await video.current.play();
                }
                const detector = new Detector({ formats: ['ean_8', 'ean_13', 'upc_a', 'code_128'] });
                const detect = async () => {
                    if (stopped || !video.current) return;
                    try {
                        const found = await detector.detect(video.current);
                        if (found[0]) {
                            setCode(found[0].rawValue);
                            setMessage('Barcode captured. Select Resolve to confirm this scan.');
                            setCamera(false);
                            return;
                        }
                    } catch {
                        setMessage('Could not read this barcode. Use manual entry.');
                    }
                    if (!stopped) timer = setTimeout(() => void detect(), 250);
                };
                void detect();
            } catch {
                setMessage('Camera access unavailable. Use a keyboard scanner or manual entry.');
                setCamera(false);
            }
        };
        void start();
        return () => {
            stopped = true;
            clearTimeout(timer);
            stream.current?.getTracks().forEach((track) => track.stop());
            stream.current = null;
        };
    }, [camera]);
    return (
        <section className="inv-scanner" aria-label="Barcode and Product code lookup">
            <div className="inv-scanner-icon">
                <i className="pi pi-barcode" aria-hidden="true" />
            </div>
            <div className="inv-scanner-content">
                <label htmlFor={`scan-${context}`}>Barcode / Product code</label>
                <div className="inv-inline">
                    <input
                        id={`scan-${context}`}
                        value={code}
                        disabled={busy}
                        autoComplete="off"
                        maxLength={512}
                        placeholder="Focus here, then scan"
                        onChange={(event) => setCode(event.target.value)}
                        onKeyDown={(event) => {
                            if ((event.key === 'Enter' || event.key === 'Tab') && code) {
                                event.preventDefault();
                                void submit(code);
                            }
                        }}
                    />
                    <button
                        type="button"
                        className="admin-button"
                        disabled={busy || !code}
                        onClick={() => void submit(code)}
                    >
                        Resolve
                    </button>
                    <button
                        type="button"
                        className="admin-button is-secondary"
                        aria-pressed={camera}
                        onClick={() => setCamera(!camera)}
                    >
                        <i className="pi pi-camera" aria-hidden="true" />
                        <span className="admin-sr-only">Toggle camera scanning</span>
                    </button>
                </div>
                <small role="status" aria-live="polite">
                    {message}
                </small>
            </div>
            {camera && (
                <video ref={video} className="inv-camera" muted playsInline aria-label="Barcode camera preview" />
            )}
        </section>
    );
}
