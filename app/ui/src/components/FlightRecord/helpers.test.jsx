import { StrictMode } from "react";
import { act, render, waitFor } from "@testing-library/react";
import { QueryClientProvider } from "@tanstack/react-query";
import { createMemoryRouter, RouterProvider } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { FlightRecord } from "./FlightRecord";
import { applyRouteDistance, isRouteDistanceNeeded, mergeFlightRecord } from "./helpers";
import { fetchFlightData } from "../../util/http";
import { queryClient } from "../../util/http/http";

const form = vi.hoisted(() => ({ flight: null, handleChange: null, mapData: null }));
const calculateDistance = vi.hoisted(() => vi.fn());
const showError = vi.hoisted(() => vi.fn());
const getEnroute = vi.hoisted(() => (customFields) => customFields?.enroute?.split(" ") ?? null);

vi.mock("../../util/http", () => ({ fetchFlightData: vi.fn() }));
vi.mock("../../hooks/useAppNotifications", () => ({ useErrorNotification: ({ isError, error }) => isError && showError(error.message) }));
// a new function on every render, like calculateDistance after the custom fields have changed
vi.mock("../../hooks/useCustomFields", () => ({
  default: () => ({ getEnroute, calculateDistance: (flight) => calculateDistance(flight) }),
}));
vi.mock("../FlightRecordAttachment/Attachments", () => ({ default: () => null }));
vi.mock("../Persons/FlightRecordPersons", () => ({ default: () => null }));
vi.mock("./FlightRecordDetails", () => ({
  default: ({ flight, handleChange }) => {
    Object.assign(form, { flight, handleChange });
    return null;
  },
}));
vi.mock("../FlightMap/FlightMap", () => ({
  default: ({ data }) => {
    form.mapData = data;
    return null;
  },
}));

const createRecord = (overrides = {}) => ({
  uuid: "a",
  date: "2026-12-01",
  departure: { place: "EDDF", time: "1000" },
  arrival: { place: "LKPR", time: "1100" },
  aircraft: { model: "C172", reg_name: "OK-ABC" },
  time: { total_time: 60, night_time: 0, pic_time: 60, cc_time: 60 },
  landings: { day: 1, night: 0 },
  sim: { type: "", time: 0 },
  pic_name: "Self",
  remarks: "stored",
  distance: 220.5,
  track: null,
  custom_fields: { known: "old", removed: "x" },
  tags: "",
  new_pdf_page: false,
  record_number: 5,
  prev_uuid: "p",
  next_uuid: "n",
  ...overrides,
});

describe("mergeFlightRecord", () => {
  it("keeps unsaved edits when only the PDF page mark changed", () => {
    const baseline = createRecord();
    const local = createRecord({
      remarks: "edited",
      departure: { place: "EDDM", time: "1000" },
      time: { ...baseline.time, night_time: 15 },
      custom_fields: { ...baseline.custom_fields, known: "new", added: "1" },
      distance: 163.2,
      new_pdf_page: true,
    });
    const server = createRecord({ new_pdf_page: true });

    expect(mergeFlightRecord(local, baseline, server)).toEqual(local);
  });

  it("takes every property that was not edited from the server", () => {
    const baseline = createRecord();
    const server = createRecord({ remarks: "changed", record_number: 6, landings: { day: 2, night: 1 } });

    expect(mergeFlightRecord(createRecord(), baseline, server)).toEqual(server);
  });

  it.each([
    ["uploaded", null, "dHJhY2s="],
    ["replaced", "b2xk", "dHJhY2s="],
    ["reset", "dHJhY2s=", null],
  ])("takes the track and the distance from the server when the track is %s", (_, before, after) => {
    const baseline = createRecord({ track: before });
    const local = createRecord({ track: before, remarks: "edited", distance: 999 });
    const server = createRecord({ track: after, distance: 250.1 });

    expect(mergeFlightRecord(local, baseline, server)).toEqual({ ...server, remarks: "edited" });
  });

  it("replaces the form completely for another record or without a baseline", () => {
    const local = createRecord({ remarks: "edited", copy_persons: "z" });
    const other = createRecord({ uuid: "b", remarks: "other" });

    expect(mergeFlightRecord(local, createRecord(), other)).toEqual(other);
    expect(mergeFlightRecord(local, null, createRecord())).toEqual(createRecord());
    expect(mergeFlightRecord({ ...local, uuid: "b" }, createRecord(), createRecord())).toEqual(createRecord());
  });

  it("shows the server result after Save and makes it the new baseline", () => {
    const baseline = createRecord();
    const local = createRecord({
      time: { ...baseline.time, total_time: 90, pic_time: NaN },
      landings: { day: "3", night: "" },
      custom_fields: { known: "new", removed: "x" },
      distance: 163.123456789,
    });
    const saved = createRecord({
      time: { total_time: 90, night_time: 0, pic_time: 0, cc_time: 90 },
      landings: { day: 3, night: 0 },
      custom_fields: { known: "new" },
      distance: 163.12346, // MySQL FLOAT
    });

    const afterSave = mergeFlightRecord(local, baseline, saved);
    expect(afterSave).toEqual(saved);

    // nothing counts as edited any more
    const next = createRecord({ time: { total_time: 30 }, landings: { day: 0, night: 0 }, custom_fields: {}, distance: 1 });
    expect(mergeFlightRecord(afterSave, saved, next)).toEqual(next);
  });

  it("drops the calculated cross-country time when the server no longer sends it", () => {
    const baseline = createRecord();
    const local = createRecord({ arrival: { place: "EDDF", time: "1100" } });
    const saved = createRecord({
      arrival: { place: "EDDF", time: "1100" },
      time: { total_time: 60, night_time: 0, pic_time: 60 },
    });

    expect(mergeFlightRecord(local, baseline, saved).time).not.toHaveProperty("cc_time");
  });

  it("keeps an edit typed after Save was clicked", () => {
    const local = createRecord({ remarks: "saved and more" });
    const saved = createRecord({ remarks: "saved" });

    expect(mergeFlightRecord(local, createRecord(), saved).remarks).toBe("saved and more");
  });

  it("handles a record without custom fields", () => {
    const stored = createRecord({ custom_fields: null });
    const local = createRecord({ custom_fields: { known: "new" } });

    expect(mergeFlightRecord(stored, stored, stored).custom_fields).toBeNull();
    expect(mergeFlightRecord(local, stored, stored).custom_fields).toEqual({ known: "new" });
  });

  it("does not modify its arguments", () => {
    const [local, baseline, server] = [createRecord({ remarks: "edited" }), createRecord(), createRecord({ track: "dA==" })];
    mergeFlightRecord(local, baseline, server);

    expect(local).toEqual(createRecord({ remarks: "edited" }));
    expect(baseline).toEqual(createRecord());
    expect(server).toEqual(createRecord({ track: "dA==" }));
  });
});

describe("isRouteDistanceNeeded", () => {
  const baseline = createRecord({ track: "dHJhY2s=" });
  const server = createRecord();
  const isNeeded = (merged, before = baseline, after = server) => isRouteDistanceNeeded(merged, before, after, getEnroute);

  it.each([
    ["departure place", { departure: { place: "EDDM", time: "1000" } }],
    ["arrival place", { arrival: { place: "EDDM", time: "1100" } }],
    ["enroute field", { custom_fields: { enroute: "EDDN" } }],
  ])("is needed when the track is removed and the %s is edited", (_, changes) => {
    expect(isNeeded(createRecord(changes))).toBe(true);
  });

  it("is not needed when the route is the stored one", () => {
    expect(isNeeded(createRecord({ remarks: "edited", departure: { place: "EDDF", time: "0900" } }))).toBe(false);
  });

  it("is not needed when no track was removed", () => {
    const merged = createRecord({ departure: { place: "EDDM", time: "1000" } });

    expect(isNeeded(merged, null)).toBe(false);
    expect(isNeeded(merged, createRecord())).toBe(false);
    expect(isNeeded(merged, baseline, baseline)).toBe(false);
    expect(isNeeded(merged, { ...baseline, uuid: "b" })).toBe(false);
  });
});

describe("applyRouteDistance", () => {
  const requested = createRecord({ departure: { place: "EDDM", time: "1000" } });

  it("sets the distance and redraws the map, keeping other edits", () => {
    const current = { ...requested, remarks: "typed since" };
    expect(applyRouteDistance(current, requested, 163, 0.5, getEnroute)).toEqual({ ...current, distance: 163, redraw: 0.5 });
  });

  it.each([
    ["another record is shown", { uuid: "b" }, 163],
    ["a track has appeared", { track: "dHJhY2s=" }, 163],
    ["the places have changed", { arrival: { place: "EDDN", time: "1100" } }, 163],
    ["the enroute field has changed", { custom_fields: { enroute: "EDDN" } }, 163],
    ["the distance is zero", {}, 0],
  ])("ignores the result when %s", (_, changes, distance) => {
    const current = { ...requested, ...changes };
    expect(applyRouteDistance(current, requested, distance, 0.5, getEnroute)).toBe(current);
  });
});

describe("FlightRecord", () => {
  let records;
  let router;

  const openRecord = async (path) => {
    router = createMemoryRouter([{ path: "/logbook/:id", element: <FlightRecord /> }], { initialEntries: [path] });
    render(
      <StrictMode>
        <QueryClientProvider client={queryClient}>
          <RouterProvider router={router} />
        </QueryClientProvider>
      </StrictMode>
    );
    await waitFor(() => expect(form.flight).not.toBeNull());
  };
  const waitForRemarks = (remarks) => waitFor(() => expect(form.flight.remarks).toBe(remarks));
  const edit = (key, value) => act(async () => form.handleChange(key, value));
  const navigate = (path) => act(async () => router.navigate(path));
  const refetch = (uuid) => act(async () => queryClient.invalidateQueries({ queryKey: ["flight", uuid] }));

  beforeEach(() => {
    records = { a: createRecord(), b: createRecord({ uuid: "b", remarks: "other" }) };
    fetchFlightData.mockImplementation(async ({ id }) => structuredClone(records[id]));
  });

  afterEach(() => {
    queryClient.clear();
    vi.clearAllMocks();
    calculateDistance.mockReset();
    Object.assign(form, { flight: null, handleChange: null, mapData: null });
  });

  it("keeps unsaved edits and redraws the map when the server copy changes", async () => {
    await openRecord("/logbook/a");
    await waitForRemarks("stored");
    await edit("remarks", "edited");
    const { redraw } = form.flight;

    records.a = { ...records.a, new_pdf_page: true };
    await refetch("a");
    await waitFor(() => expect(form.flight.new_pdf_page).toBe(true));
    expect(form.flight.remarks).toBe("edited");
    expect(form.flight.redraw).not.toBe(redraw);

    records.a = { ...records.a, track: "dHJhY2s=", distance: 250.1 };
    await refetch("a");
    await waitFor(() => expect(form.flight.track).toBe("dHJhY2s="));
    expect(form.flight).toMatchObject({ remarks: "edited", distance: 250.1 });
    expect(form.mapData[0]).toMatchObject({ track: "dHJhY2s=", distance: 250.1 });
  });

  it("keeps an edit typed while the refetch is running", async () => {
    await openRecord("/logbook/a");
    await waitForRemarks("stored");

    let respond;
    fetchFlightData.mockImplementationOnce(() => new Promise((resolve) => { respond = resolve; }));
    let pending;
    await act(async () => { pending = queryClient.invalidateQueries({ queryKey: ["flight", "a"] }); });
    await edit("remarks", "typed");
    await act(async () => {
      respond(createRecord({ new_pdf_page: true }));
      await pending;
    });

    await waitFor(() => expect(form.flight.new_pdf_page).toBe(true));
    expect(form.flight.remarks).toBe("typed");
  });

  it("follows the server again after Save", async () => {
    await openRecord("/logbook/a");
    await waitForRemarks("stored");
    await edit("remarks", "edited");
    await edit("landings.day", "3");

    records.a = createRecord({ remarks: "edited", landings: { day: 3, night: 0 } });
    await refetch("a");
    await waitFor(() => expect(form.flight.landings.day).toBe(3));

    records.a = createRecord({ remarks: "changed later" });
    await refetch("a");
    await waitForRemarks("changed later");
    expect(form.flight.landings.day).toBe(1);
  });

  it("resets the form when switching between records, also from the cache", async () => {
    await openRecord("/logbook/a");
    await waitForRemarks("stored");
    await edit("remarks", "edited");

    await navigate("/logbook/b");
    await waitForRemarks("other");
    fetchFlightData.mockClear();
    await navigate("/logbook/a");
    await waitForRemarks("stored");
    expect(fetchFlightData).not.toHaveBeenCalled();
  });

  it("resets the form when returning to a record before the other one has loaded", async () => {
    await openRecord("/logbook/a");
    await waitForRemarks("stored");
    await edit("remarks", "edited");

    fetchFlightData.mockImplementationOnce(() => new Promise(() => { }));
    await navigate("/logbook/b");
    await navigate("/logbook/a");
    await waitForRemarks("stored");
  });

  it("shows the stored record after a new one is saved and keeps later edits", async () => {
    await openRecord("/logbook/new");
    await edit("remarks", "draft");
    await edit("landings.day", "2");

    records.c = createRecord({ uuid: "c", remarks: "draft", landings: { day: 2, night: 0 } });
    await edit("uuid", "c");
    await navigate("/logbook/c");
    await waitFor(() => expect(form.flight.record_number).toBe(5));
    expect(form.flight).toMatchObject(records.c);

    await edit("remarks", "edited");
    records.c = { ...records.c, new_pdf_page: true };
    await refetch("c");
    await waitFor(() => expect(form.flight.new_pdf_page).toBe(true));
    expect(form.flight.remarks).toBe("edited");
  });

  describe("after a track is removed", () => {
    // reset track and delete track attachment both end in this refetch
    const removeTrack = async () => {
      records.a = createRecord();
      await refetch("a");
      await waitFor(() => expect(form.flight.track).toBeNull());
    };

    beforeEach(async () => {
      records.a = createRecord({ track: "dHJhY2s=", distance: 250.1 });
      await openRecord("/logbook/a");
      await waitForRemarks("stored");
    });

    it("recalculates the distance when a place was edited", async () => {
      calculateDistance.mockResolvedValue(163.2);
      await edit("departure.place", "EDDM");
      await removeTrack();

      await waitFor(() => expect(form.flight.distance).toBe(163.2));
      expect(calculateDistance).toHaveBeenCalledTimes(1);
      expect(calculateDistance.mock.calls[0][0]).toMatchObject({ uuid: "a", departure: { place: "EDDM" } });
      expect(form.mapData[0]).toMatchObject({ distance: 163.2, departure: { place: "EDDM" } });
      expect(form.flight.departure.place).toBe("EDDM");
    });

    it("keeps the server distance when the route was not edited", async () => {
      await edit("remarks", "edited");
      await removeTrack();

      expect(form.flight).toMatchObject({ remarks: "edited", distance: 220.5 });
      expect(calculateDistance).not.toHaveBeenCalled();
    });

    it("ignores a late result after switching to another record", async () => {
      let respond;
      calculateDistance.mockImplementation(() => new Promise((resolve) => { respond = resolve; }));
      await edit("departure.place", "EDDM");
      await removeTrack();
      await waitFor(() => expect(calculateDistance).toHaveBeenCalledTimes(1));

      await navigate("/logbook/b");
      await waitForRemarks("other");
      const { flight } = form;
      await act(async () => respond(163.2));

      expect(form.flight).toBe(flight);
    });

    it("keeps the form and reports the error when the request fails", async () => {
      calculateDistance.mockRejectedValue(new Error("no connection"));
      await edit("departure.place", "EDDM");
      await removeTrack();

      await waitFor(() => expect(showError).toHaveBeenCalledWith("no connection"));
      expect(form.flight).toMatchObject({ distance: 220.5, departure: { place: "EDDM" } });
      expect(calculateDistance).toHaveBeenCalledTimes(1);
    });
  });
});
