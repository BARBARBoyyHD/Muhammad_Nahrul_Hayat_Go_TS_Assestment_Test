import { useReducer, useCallback } from "react";
import type { GenerateRequest } from "../types/voucher";
import { checkVoucher, generateVoucher } from "../api/voucher";

export type VoucherState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "success"; seats: string[]; crewId: string }
  | { status: "error"; errorType: "conflict" | "server"; message: string };

type Action =
  | { type: "LOADING" }
  | { type: "SUCCESS"; seats: string[]; crewId: string }
  | { type: "ERROR"; errorType: "conflict" | "server"; message: string }
  | { type: "RESET" };

function voucherReducer(_state: VoucherState, action: Action): VoucherState {
  switch (action.type) {
    case "LOADING":
      return { status: "loading" };
    case "SUCCESS":
      return { status: "success", seats: action.seats, crewId: action.crewId };
    case "ERROR":
      return { status: "error", errorType: action.errorType, message: action.message };
    case "RESET":
      return { status: "idle" };
  }
}

export function useVoucher() {
  const [state, dispatch] = useReducer(voucherReducer, { status: "idle" });

  const generate = useCallback(async (req: GenerateRequest) => {
    dispatch({ type: "LOADING" });
    try {
      const check = await checkVoucher({
        flightNumber: req.flightNumber,
        date: req.date,
      });
      if (check.exists) {
        dispatch({
          type: "ERROR",
          errorType: "conflict",
          message: `Vouchers already exist for flight ${req.flightNumber} on ${req.date}`,
        });
        return;
      }
      const result = await generateVoucher(req);
      dispatch({ type: "SUCCESS", seats: result.seats, crewId: req.id });
    } catch (err) {
      dispatch({
        type: "ERROR",
        errorType: "server",
        message: err instanceof Error ? err.message : "Unknown error",
      });
    }
  }, []);

  const reset = useCallback(() => {
    dispatch({ type: "RESET" });
  }, []);

  return { state, generate, reset };
}
