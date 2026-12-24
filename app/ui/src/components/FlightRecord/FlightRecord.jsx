import { useLocation, useParams } from "react-router-dom";
import { useCallback, useEffect, useEffectEvent, useMemo, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
// MUI UI elements
import Grid from "@mui/material/Grid";
import LinearProgress from '@mui/material/LinearProgress';
// Custom
import FlightRecordDetails from "./FlightRecordDetails";
import { useErrorNotification } from "../../hooks/useAppNotifications";
import { FLIGHT_INITIAL_STATE } from "../../constants/constants";
import FlightMap from "../FlightMap/FlightMap";
import Attachments from "../FlightRecordAttachment/Attachments";
import FlightRecordPersons from "../Persons/FlightRecordPersons";
import { useFlightQuery } from "../../hooks/queries";
import useCustomFields from "../../hooks/useCustomFields";
import { applyRouteDistance, isRouteDistanceNeeded, mergeFlightRecord } from "./helpers";

const gridSize = { xs: 12, sm: 12, md: 6, lg: 6, xl: 6 };

export const FlightRecord = () => {
  const { id } = useParams();
  const [flight, setFlight] = useState({ ...FLIGHT_INITIAL_STATE, uuid: id });
  const baselineRef = useRef(null); // last server copy of the record shown in the form
  const location = useLocation();

  const { data, isLoading, isError, error } = useFlightQuery(id, { enabled: id !== "new" });
  useErrorNotification({ isError, error, fallbackMessage: 'Failed to load flight record' });

  const { calculateDistance, getEnroute } = useCustomFields();
  const { mutate: requestDistance, isError: isDistanceError, error: distanceError } = useMutation({
    mutationFn: (requested) => calculateDistance(requested),
    onSuccess: (distance, requested) => {
      const redraw = Math.random();
      setFlight((flight) => applyRouteDistance(flight, requested, distance, redraw, getEnroute));
    },
  });
  useErrorNotification({ isError: isDistanceError, error: distanceError, fallbackMessage: 'Failed to calculate distance' });

  // reads the latest form state without making the effect below depend on it
  const updateRouteDistance = useEffectEvent((baseline, data) => {
    const merged = mergeFlightRecord(flight, baseline, data);
    if (isRouteDistanceNeeded(merged, baseline, data, getEnroute)) {
      requestDistance(merged);
    }
  });

  useEffect(() => {
    const baseline = baselineRef.current;
    baselineRef.current = id === "new" ? null : data ?? null;

    if (id === "new") {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setFlight({
        ...FLIGHT_INITIAL_STATE,
        uuid: "new",
        ...location.state
      });
      return;
    }

    if (data) {
      const redraw = Math.random();
      setFlight((flight) => ({ ...mergeFlightRecord(flight, baseline, data), redraw }));
      updateRouteDistance(baseline, data);
    }
  }, [data, id, location.state]);

  const mapData = useMemo(() => {
    if (flight) return [flight];
    return [];
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [flight.redraw, flight.distance]);

  const handleChange = useCallback((key, value) => {
    setFlight((flight) => {
      const keys = key.split('.'); // Split key by dots to handle nesting
      let updatedFlight = { ...flight }; // Create a shallow copy of the flight object
      let current = updatedFlight;

      // Traverse and create nested objects as needed
      keys.forEach((k, index) => {
        if (index === keys.length - 1) {
          // Update the final key with the new value
          current[k] = value;
        } else {
          // Ensure the next level exists
          current[k] = current[k] ? { ...current[k] } : {};
          current = current[k];
        }
      });

      return updatedFlight;
    });
  }, []);

  const options = useMemo(() =>
    flight?.track
      ? { routes: false, tracks: true, airport_ids: true, icon: 'ico' }
      : { routes: true, tracks: false, airport_ids: true, icon: 'ico' }
    , [flight.track]);

  return (
    <>
      {isLoading && <LinearProgress />}
      <Grid container spacing={1}>
        <Grid size={gridSize}>
          <FlightRecordDetails flight={flight} handleChange={handleChange} setFlight={setFlight} />
          <Attachments id={id} />
          <FlightRecordPersons id={id} />
        </Grid>

        <Grid size={gridSize}>
          <FlightMap data={mapData} options={options} />
        </Grid>
      </Grid>
    </>
  );
}

export default FlightRecord;