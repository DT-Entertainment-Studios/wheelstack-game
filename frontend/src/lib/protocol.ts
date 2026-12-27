export type Mode = 'four' | 'full';
export type Action =
  | 'local'
  | 'create'
  | 'join'
  | 'invite'
  | 'cancel'
  | 'accept'
  | 'decline'
  | 'start'
  | 'leave'
  | 'mode';
export type Command =
  'drop' | 'ask' | 'approve' | 'reject' | 'cancel' | 'resign' | 'replay';
export interface Invitation {
  ID: string;
  Code: string;
  From: string;
  To: string;
}
export interface Presence {
  User: string;
  Code: string;
  Free: string[];
  Inbox: Invitation[];
  Sent: Invitation[];
}
export interface Cell {
  X: number;
  Y: number;
}
export interface Move extends Cell {
  Player: number;
  Used: boolean;
}
export interface Round {
  ID: string;
  Board: number[][];
  Turn: number;
  Scores: number[];
  Moves: Move[] | null;
  Lines: { Start: Cell; End: Cell }[] | null;
  Result: { Winner: number; Resigned: boolean } | null;
  Pending: { ID: string; Player: number; Index: number } | null;
  Votes: boolean[];
}
export interface Snapshot {
  Code: string;
  Mode: Mode;
  Players: string[];
  Connected: boolean[];
  Me: number;
  Closed: boolean;
  Game: Round | null;
}
export interface Failure {
  Error: string;
}
