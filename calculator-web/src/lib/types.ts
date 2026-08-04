// Types mirroring the Go backend API contract.
//
// The backend returns a discriminated response: {ok:true, result} on success,
// {ok:false, error:{type, message, position?}} on failure. The frontend adds a
// "network" type for connectivity failures that never reached the backend.

export type AngleMode = "deg" | "rad";

export type ErrorType = "syntax" | "domain" | "internal" | "network";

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
