import type { HistoryEntry } from "../lib/history";

interface HistoryProps {
  entries: HistoryEntry[];
  onSelect: (entry: HistoryEntry) => void;
  onClear: () => void;
}

function formatTime(ts: number): string {
  return new Date(ts).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function History({ entries, onSelect, onClear }: HistoryProps) {
  return (
    <div className="history">
      <div className="history-header">
        <span className="history-title">History</span>
        {entries.length > 0 && (
          <button className="history-clear" onClick={onClear}>
            Clear
          </button>
        )}
      </div>
      <div className="history-list">
        {entries.length === 0 ? (
          <div className="history-empty">No calculations yet</div>
        ) : (
          entries.map((entry) => (
            <button
              key={entry.id}
              className="history-item"
              onClick={() => onSelect(entry)}
            >
              <div className="history-item-main">
                <span className="history-expr">{entry.expression}</span>
                <span className="history-result">
                  = {entry.result}
                  {entry.angleMode === "rad" && (
                    <span className="history-mode">RAD</span>
                  )}
                </span>
              </div>
              <span className="history-time">{formatTime(entry.timestamp)}</span>
            </button>
          ))
        )}
      </div>
    </div>
  );
}
