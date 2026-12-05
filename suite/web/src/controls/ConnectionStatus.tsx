import { Loading } from "./States.js";

const stateLabels = {
  connected: "Connected",
  offline: "Offline",
  reconnecting: "Reconnecting",
  connecting: "Connecting",
};

export type ConnectionState = keyof typeof stateLabels;

export interface ConnectionStatusProps {
  state: ConnectionState;
  labels?: Partial<Record<ConnectionState, string>>;
}

/** Keep mounted as the app's connection state changes. */
export function ConnectionStatus({ state, labels }: ConnectionStatusProps) {
  return (
    <span role="status" aria-live="polite" aria-atomic="true" data-slot="connection-status" data-state={state}>
      <span className="ui-connection-mark" aria-hidden="true" />
      {labels?.[state] ?? stateLabels[state]}
    </span>
  );
}

export interface ConnectingScreenProps {
  label?: string;
  description?: string;
}

/** An in-page loading state for an app waiting for a connection. */
export function ConnectingScreen({ label = stateLabels.connecting, description }: ConnectingScreenProps) {
  return (
    <div data-slot="connecting-screen" className="ui-connecting-screen">
      <Loading label={label} />
      {description && <p>{description}</p>}
    </div>
  );
}
