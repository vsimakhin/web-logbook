const INTEGER_PATHS = /^(landings\.|time\.|sim\.time$)/;

const isObject = (value) => value !== null && typeof value === 'object';

const toInteger = (value) => parseInt(value, 10) || 0;

// Compares two values the way the server stores them, so that a value which was only
// converted during Save (landings typed as text, distance rounded to a MySQL FLOAT)
// is not taken for an unsaved edit
const isSameValue = (path, a, b) => {
  if (INTEGER_PATHS.test(path)) return toInteger(a) === toInteger(b);
  if (path === 'distance') return Math.fround(a) === Math.fround(b);
  return a === b;
};

// Nested objects are merged key by key: Save also changes values next to the edited ones
// (calculated time.cc_time, removed unknown custom fields) and those come from the server
const mergeValue = (path, local, baseline, server) => {
  if (isObject(local) || isObject(server)) {
    const keys = new Set([...Object.keys(local ?? {}), ...Object.keys(server ?? {})]);
    const merged = {};

    keys.forEach((key) => {
      const value = mergeValue(path ? `${path}.${key}` : key, local?.[key], baseline?.[key], server?.[key]);
      if (value !== undefined) merged[key] = value;
    });

    return merged;
  }

  const isEdited = !isSameValue(path, local, baseline) && !isSameValue(path, local, server);
  return isEdited ? local : server;
};

/**
 * Merge a refetched flight record into the form state without losing unsaved edits
 * @param {object} local - Current form state
 * @param {object|null} baseline - Previous server copy of the record, null if there is none
 * @param {object} server - New server copy of the record
 * @returns {object} - New form state
 */
export const mergeFlightRecord = (local, baseline, server) => {
  if (!baseline || baseline.uuid !== server.uuid || local.uuid !== server.uuid) {
    return { ...server };
  }

  const merged = mergeValue('', local, baseline, server);

  // a new or removed track defines the distance, whatever was calculated in the form before
  if (server.track !== baseline.track) {
    merged.track = server.track;
    merged.distance = server.distance;
  }

  return merged;
};

const isSameRoute = (a, b, getEnroute) => (
  a.departure?.place === b.departure?.place
  && a.arrival?.place === b.arrival?.place
  && (getEnroute(a.custom_fields) ?? []).join() === (getEnroute(b.custom_fields) ?? []).join()
);

/**
 * Check if the distance has to be recalculated after a refetch: when a track is removed the
 * server calculates the distance from the stored route, which does not fit an unsaved route
 * @param {object} merged - Form state after mergeFlightRecord
 * @param {object|null} baseline - Previous server copy of the record, null if there is none
 * @param {object} server - New server copy of the record
 * @param {function} getEnroute - getEnroute from useCustomFields
 * @returns {boolean}
 */
export const isRouteDistanceNeeded = (merged, baseline, server, getEnroute) => (
  baseline?.uuid === server.uuid
  && Boolean(baseline.track)
  && !server.track
  && !isSameRoute(merged, server, getEnroute)
);

/**
 * Put a recalculated distance into the form state, unless the form has moved on since the request:
 * another record is shown, a track has appeared or the route has changed
 * @param {object} current - Current form state
 * @param {object} requested - Form state the distance was calculated for
 * @param {number} distance - Calculated distance
 * @param {number} redraw - New redraw value for the map
 * @param {function} getEnroute - getEnroute from useCustomFields
 * @returns {object} - New form state, or the same object if the result is ignored
 */
export const applyRouteDistance = (current, requested, distance, redraw, getEnroute) => {
  const isOutdated = current.uuid !== requested.uuid || current.track || !isSameRoute(current, requested, getEnroute);
  return !distance || isOutdated ? current : { ...current, distance, redraw };
};
