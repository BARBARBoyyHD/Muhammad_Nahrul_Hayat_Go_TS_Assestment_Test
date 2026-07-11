import Layout from "../components/Layout";
import VoucherForm from "../components/VoucherForm";
import VoucherResult from "../components/VoucherResult";
import ErrorBanner from "../components/ErrorBanner";
import { useVoucher } from "../hooks/useVoucher";
import type { GenerateRequest } from "../types/voucher";

export default function HomePage() {
  const { state, generate, reset } = useVoucher();

  function handleSubmit(data: GenerateRequest) {
    generate(data);
  }

  return (
    <Layout>
      {state.status === "error" && (
        <ErrorBanner type={state.errorType} message={state.message} onClose={reset} />
      )}
      <VoucherForm onSubmit={handleSubmit} isLoading={state.status === "loading"} />
      {state.status === "success" && (
        <VoucherResult seats={state.seats} crewId={state.crewId} onReset={reset} />
      )}
    </Layout>
  );
}
