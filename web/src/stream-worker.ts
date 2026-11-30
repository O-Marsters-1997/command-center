const ports = new Set<MessagePort>();
let source: EventSource | undefined;

function broadcast(type: "event" | "up" | "down") {
  for (const port of ports) port.postMessage({ type });
}

function connect() {
  source = new EventSource("/stream");
  source.onopen = () => broadcast("up");
  source.onerror = () => broadcast("down");
  source.onmessage = () => broadcast("event");
}

(self as unknown as { onconnect: (e: MessageEvent) => void }).onconnect = (e) => {
  const port = e.ports[0] as MessagePort;
  ports.add(port);
  port.start();
  if (!source) connect();
};
