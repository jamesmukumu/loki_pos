import { Dialog } from 'primereact/dialog';
import { useRef, type ReactNode } from 'react';

export default function ConfirmationDialog({
    visible,
    title,
    children,
    confirmLabel,
    busy,
    error,
    onCancel,
    onConfirm,
    cancelLabel = 'Cancel',
    busyLabel = 'Working…',
}: {
    visible: boolean;
    title: string;
    children: ReactNode;
    confirmLabel: string;
    busy: boolean;
    error?: string;
    onCancel: () => void;
    onConfirm: () => void;
    cancelLabel?: string;
    busyLabel?: string;
}) {
    const cancel = useRef<HTMLButtonElement>(null);
    return (
        <Dialog
            visible={visible}
            header={title}
            onHide={() => {
                if (!busy) onCancel();
            }}
            onShow={() => cancel.current?.focus()}
            focusOnShow={false}
            className="pos-admin workspace-confirm-dialog"
            modal
            blockScroll
            draggable={false}
            closable={!busy}
            closeOnEscape={!busy}
            dismissableMask={false}
        >
            <div className="workspace-confirm-body">
                <span className="workspace-confirm-icon">
                    <i className="pi pi-exclamation-triangle" aria-hidden="true" />
                </span>
                <div>{children}</div>
            </div>
            {error && (
                <p className="workspace-error" role="alert">
                    {error}
                </p>
            )}
            <div className="workspace-confirm-controls">
                <button
                    ref={cancel}
                    type="button"
                    className="admin-button admin-button-secondary"
                    disabled={busy}
                    onClick={onCancel}
                >
                    {cancelLabel}
                </button>
                <button
                    type="button"
                    className="admin-button admin-button-danger"
                    disabled={busy}
                    onClick={() => {
                        if (!busy) onConfirm();
                    }}
                >
                    {busy ? busyLabel : confirmLabel}
                </button>
            </div>
        </Dialog>
    );
}
