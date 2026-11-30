export type CallState = "dialing" | "ringing_out" | "ringing_in" | "active" | "held" | "ended";
export type CallResult = "answered" | "missed" | "rejected" | "failed" | "forwarded";

export interface CallInfo {
  id: string;
  account: string;
  direction: "in" | "out";
  remote: string;
  /** Caller name supplied by the provider/PBX, when it sends one. */
  remoteName?: string;
  state: CallState;
  muted: boolean;
  startedAt: string;
  answeredAt?: string | null;
  result?: CallResult;
  endCode?: number;
  /** Reason phrase the server sent with the final response, when any. */
  endReason?: string;
}
