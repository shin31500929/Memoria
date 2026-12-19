import { describe, expect, it } from "vitest";
import { emptyQueueState, pullFromQueue, syncQueue } from "./bouquetQueue";

const ids = (n: number, from = 0) => Array.from({ length: n }, (_, i) => `p${from + i}`);

describe("bouquet queue", () => {
  it("shows the first 60 photos and queues the rest", () => {
    const s = syncQueue(emptyQueueState(), ids(65));
    expect(s.slots).toEqual(ids(60));
    expect(s.queue).toEqual(ids(5, 60));
  });

  it("leaves empty slots as flowers when there are fewer than 60 photos", () => {
    const s = syncQueue(emptyQueueState(), ids(3));
    expect(s.slots.slice(0, 4)).toEqual(["p0", "p1", "p2", null]);
    expect(s.queue).toEqual([]);
  });

  it("replaces a pulled photo with the next in line and requeues it", () => {
    const s = pullFromQueue(syncQueue(emptyQueueState(), ids(62)), 5);
    expect(s.slots[5]).toBe("p60");
    expect(s.queue).toEqual(["p61", "p5"]);
  });

  it("puts the pulled photo back when nobody is waiting", () => {
    const s = pullFromQueue(syncQueue(emptyQueueState(), ids(10)), 2);
    expect(s.slots[2]).toBe("p2");
    expect(s.queue).toEqual([]);
  });

  it("fills a removed photo's slot from the queue and appends new photos", () => {
    let s = syncQueue(emptyQueueState(), ids(61));
    s = syncQueue(s, [...ids(61).filter((id) => id !== "p0"), "new"]);
    expect(s.slots[0]).toBe("p60");
    expect(s.queue).toEqual(["new"]);
  });
});
