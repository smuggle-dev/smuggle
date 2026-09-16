export default function ErrorBanner({ message }: { message: string }) {
  return (
    <div className="card error" role="alert">
      {message}
    </div>
  );
}
