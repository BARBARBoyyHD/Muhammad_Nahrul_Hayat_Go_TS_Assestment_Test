interface ErrorBannerProps {
  type: "conflict" | "server";
  message: string;
  onClose: () => void;
}

const headings: Record<ErrorBannerProps["type"], string> = {
  conflict: "Voucher Generation Conflict",
  server: "Generation Failed",
};

export default function ErrorBanner({ type, message, onClose }: ErrorBannerProps) {
  return (
    <div className="flex items-center gap-4 bg-red-50 border-l-4 border-error p-4 rounded-r-lg shadow-sm">
      <span className="material-symbols-outlined text-error">warning</span>
      <div className="flex-1">
        <h3 className="font-bold text-error">{headings[type]}</h3>
        <p className="text-body-sm text-red-800">{message}</p>
      </div>
      <button className="text-on-surface-variant hover:text-on-surface transition-colors" onClick={onClose} type="button">
        <span className="material-symbols-outlined">close</span>
      </button>
    </div>
  );
}
