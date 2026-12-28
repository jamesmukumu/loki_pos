import { useState } from 'react';

export default function ProductImage({ src, name }: { src: string; name: string }) {
    const [failedSource, setFailedSource] = useState<string>();
    if (!src || failedSource === src) {
        return (
            <span className="inv-product-placeholder" role="img" aria-label={`No image for ${name}`}>
                No image
            </span>
        );
    }
    return <img src={src} alt={name} loading="lazy" onError={() => setFailedSource(src)} />;
}
