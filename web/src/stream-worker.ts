const ports = new Set<MessagePort>();
let source: EventSource | undefined;
let opened = false;

function broadcast(message: unknown) {
  for (const port of ports) port.postMessage(message);
}

function connect() {
  source = new EventSource("/stream");
  source.onopen = () => {
    if (opened) broadcast({ type: "reconnect" });
    opened = true;
  };
  source.onmessage = (e: MessageEvent<string>) => broadcast({ type: "event", event: JSON.parse(e.data) });
}

(self as unknown as { onconnect: (e: MessageEvent) => void }).onconnect = (e) => {
  const port = e.ports[0] as MessagePort;
  ports.add(port);
  port.start();
  if (!source) connect();
};
