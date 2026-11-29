import { useCallback, useMemo } from "react";
import dayjs from "dayjs";
import { Link } from "react-router";
import { useGridApiRef } from "@mui/x-data-grid";
// MUI components
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
// MUI icons
import ContactPageOutlinedIcon from '@mui/icons-material/ContactPageOutlined';
// Custom
import { calculateExpiry } from "./helpers";
import useSettings from "../../hooks/useSettings";
import XDataGrid from "../UIElements/XDataGrid/XDataGrid";
import CSVExportButton from "../UIElements/CSVExportButton";
import NewLicenseRecordButton from "./NewLicenseRecordButton";

export const LicensingTable = ({ data, isLoading }) => {
  const apiRef = useGridApiRef();
  const { settings, isSettingsLoading, dateFieldsFormat } = useSettings();

  const getExpireColor = useCallback((days) => {
    const warning = settings?.licenses_expiration?.warning_period || 90;

    if (days < 0) return 'error';
    if (days < warning) return 'warning';
    return 'inherit';
  }, [settings]);

  const columns = useMemo(() => {
    if (isSettingsLoading) {
      return [];
    }

    return [
      {
        field: "category",
        headerName: "Category",
        headerAlign: "center",
        width: 150,
        renderCell: (params) => (
          <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
            <Typography sx={{ fontWeight: 500 }}>
              {params.formattedValue}
            </Typography>
          </Box>
        ),
      },
      {
        field: "name",
        headerName: "Name",
        headerAlign: "center",
        width: 250,
        renderCell: (params) => (
          <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
            <Typography variant="body2" sx={{ color: "primary.main" }}>
              <Link to={`/licensing/${params.row.uuid}`} style={{ textDecoration: 'none', color: "inherit" }}>
                {params.formattedValue}
              </Link>
            </Typography>
          </Box>
        ),
        rowSpanValueGetter: () => null,
      },
      {
        field: "number",
        headerName: "Number",
        headerAlign: "center",
        width: 200,
        rowSpanValueGetter: () => null,
      },
      {
        field: "issued",
        headerName: "Issued",
        headerAlign: "center",
        type: "date",
        align: "center",
        valueGetter: (value) => (value ? dayjs(value, 'YYYY-MM-DD') : null),
        valueFormatter: (value) => (value ? dayjs(value).format(dateFieldsFormat) : ''),
        rowSpanValueGetter: () => null,
      },
      {
        field: "valid_from",
        headerName: "Valid From",
        headerAlign: "center",
        type: "date",
        align: "center",
        valueGetter: (value) => (value ? dayjs(value, 'YYYY-MM-DD').toDate() : null),
        valueFormatter: (value) => (value ? dayjs(value).format(dateFieldsFormat) : ''),
        rowSpanValueGetter: () => null,
      },
      {
        field: "valid_until",
        headerName: "Valid Until",
        headerAlign: "center",
        align: "center",
        type: "date",
        valueGetter: (value) => (value ? dayjs(value, 'YYYY-MM-DD').toDate() : null),
        valueFormatter: (value) => (value ? dayjs(value).format(dateFieldsFormat) : ''),
        rowSpanValueGetter: () => null,
      },
      {
        field: "expire",
        headerName: "Expire",
        headerAlign: "center",
        width: 150,
        renderCell: (params) => {
          const expiry = calculateExpiry(params.row.valid_until ? dayjs(params.row.valid_until, 'YYYY-MM-DD') : null);
          if (!expiry) return null;

          return (
            <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
              <Typography variant="body2" color={getExpireColor(expiry.diffDays)}>
                {expiry.diffDays < 0
                  ? 'Expired'
                  : `${expiry.months > 0 ? `${expiry.months} month${expiry.months === 1 ? '' : 's'} ` : ''}${expiry.days} day${expiry.days === 1 ? '' : 's'}`}
              </Typography>
            </Box >
          );
        },
        rowSpanValueGetter: () => null,
      },
      {
        field: "remarks",
        headerName: "Remarks",
        headerAlign: "center",
        width: 250,
        rowSpanValueGetter: () => null,
      },
    ];
  }, [isSettingsLoading, getExpireColor, dateFieldsFormat]);

  const customActions = useMemo(() => (
    <>
      <NewLicenseRecordButton />
      <CSVExportButton apiRef={apiRef} type="licensing" />
    </>
  ), [apiRef]);

  return (
    <XDataGrid
      apiRef={apiRef}
      tableId='licensing'
      title="Licensing"
      icon={<ContactPageOutlinedIcon />}
      loading={isLoading}
      rows={data}
      columns={columns}
      getRowId={(row) => row.uuid}
      showAggregationFooter={false}
      disableColumnMenu
      customActions={customActions}
      rowSpanning={true}
    />
  )
}

export default LicensingTable;