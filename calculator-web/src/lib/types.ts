// Types mirroring the Go backend API contract.

export type ErrorType = "syntax" | "domain";

export interface CalculateSuccess {
  ok: true;
  result: string;
}

export interface CalculateError {
  ok: false;
  error: {
    type: ErrorType;
    message: string;
    position?: number;
  };
}

export type CalculateResponse = CalculateSuccess | CalculateError;
