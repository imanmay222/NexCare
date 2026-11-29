export const LoadingOverlay = () => (
    <div
        style={{ zIndex: 9999 }}
        className="fixed inset-0 flex flex-col items-center justify-center bg-black/50 transition-all"
    >
        <div className="custom-spinner"></div>

        <p className="mt-4 text-white font-medium text-sm animate-pulse">
            Loading...
        </p>
    </div>
);