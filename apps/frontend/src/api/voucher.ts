import type { CheckRequest, CheckResponse, GenerateRequest, GenerateResponse } from "../types/voucher";

export async function checkVoucher(req: CheckRequest): Promise<CheckResponse> {
  const res = await fetch("/api/check", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.message || "Failed to check voucher");
  }
  return res.json();
}

export async function generateVoucher(req: GenerateRequest): Promise<GenerateResponse> {
  const res = await fetch("/api/generate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.message || "Failed to generate voucher");
  }
  return res.json();
}
