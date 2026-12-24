import { useMemo } from 'react';
import { GridActionsCell, useGridApiRef } from '@mui/x-data-grid';
// MUI UI elements
import Typography from '@mui/material/Typography';
import Box from '@mui/material/Box';
import LinearProgress from '@mui/material/LinearProgress';
import Tooltip from '@mui/material/Tooltip';
// MUI Icons
import CalculateOutlinedIcon from '@mui/icons-material/CalculateOutlined';
import SecurityUpdateGoodOutlinedIcon from '@mui/icons-material/SecurityUpdateGoodOutlined';
// Custom components and libraries
import { evaluateCurrency, formatCurrencyValue, timeframeUnitOptions, getCurrencyExpiryForRule, getStatusBarColor, parseSubMetrics, isTimeMetric } from './helpers';
import { calculateExpiry } from '../Licensing/helpers';
import dayjs from 'dayjs';
import NewCurrencyButton from './NewCurrencyButton';
import EditCurrencyButton from './EditCurrencyButton';
import DeleteCurrencyButton from './DeleteCurrencyButton';
import HelpButton from './HelpButton';
import useSettings from '../../hooks/useSettings';
import XDataGrid from '../UIElements/XDataGrid/XDataGrid';
import TableActionHeader from '../UIElements/TableActionHeader';

const getLabel = (metricValue, metricOptions) => {
  const option = metricOptions.find(opt => opt.value === metricValue);
  return option ? option.label : metricValue;
}

const formatTimeFrame = (timeFrame, dateFieldsFormat) => {
  if (!timeFrame) return '—';

  const { unit, value, since } = timeFrame;
  const label = timeframeUnitOptions.find(
    (option) => option.value === unit
  )?.label;

  if (unit === 'all_time') return label;
  if (unit === 'since') return since ? `Since ${dayjs(since, "YYYY-MM-DD").format(dateFieldsFormat)}` : '—';

  return value ? `${value} ${label}` : '—';
};

// Expects a target already converted by isTimeMetric. Fractional hours may leave float noise (1.1 * 60 = 66.00000000000001)
const formatTarget = (target, metric, timeFieldsFormat) => (
  formatCurrencyValue(metric.includes('time') ? Math.round(target) : target, metric, timeFieldsFormat)
);

const MetricCell = ({ row, metricOptions, timeFieldsFormat }) => {
  const metricValue = row.metric;
  const mainLabel = getLabel(metricValue, metricOptions);
  const subMetrics = parseSubMetrics(row.sub_metrics);

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', justifyContent: 'center' }}>
      <Typography>{mainLabel}</Typography>
      {subMetrics.map((sub, i) => {
        const subLabel = getLabel(sub.metric, metricOptions);
        const formattedTarget = formatTarget(isTimeMetric(sub.metric, sub.target_value), sub.metric, timeFieldsFormat);
        return (
          <Typography key={sub.id || i} variant="caption" color="text.secondary">
            ↳ {subLabel} {sub.comparison} {formattedTarget}
          </Typography>
        );
      })}
    </Box>
  );
}

const ExpireCell = ({ row, currencyResults }) => {
  const { status, expiry } = currencyResults.get(row.uuid) ?? {};
  const today = dayjs().startOf('day');
  const days = dayjs(expiry).startOf('day').diff(today, 'day');

  if (days === null || days === undefined) {
    const isDaysWindow = row?.time_frame?.unit === 'days';
    const isTimeMetric = typeof row?.metric === 'string' && row.metric.startsWith('time');
    if (isDaysWindow && isTimeMetric && status && status.meetsRequirement === false) {
      return (
        <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
          <Typography variant="body2" color={'error'}>Expired</Typography>
        </Box>
      );
    }
    return '—';
  }

  const exp = calculateExpiry(expiry);
  if (!exp) return '—';

  const text = exp.diffDays < 0
    ? 'Expired'
    : `${exp.months > 0 ? `${exp.months} month${exp.months === 1 ? '' : 's'} ` : ''}${exp.days} day${exp.days === 1 ? '' : 's'}`;
  // Currency-specific coloring: yellow in the last ~third of the window (≈30 days), red if expired
  const color = exp.diffDays < 0 ? 'error' : (exp.diffDays < 30 ? 'warning' : 'inherit');
  return (
    <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
      <Typography variant="body2" color={color}>{text}</Typography>
    </Box>
  );
}

const getPercent = (current, target) => {
  if (target === 0) return current > 0 ? 100 : 0;
  return (current / target) * 100;
};

// Used while a rule has no result, i.e. the logbook data is missing (an empty logbook is evaluated)
const EMPTY_STATUS = { current: 0, meetsRequirement: false, subResults: [] };

const StatusCell = ({ row, metricOptions, currencyResults, timeFieldsFormat }) => {
  const status = currencyResults.get(row.uuid)?.status ?? EMPTY_STATUS;

  const value = formatCurrencyValue(status.current, row.metric, timeFieldsFormat);
  const target = isTimeMetric(row.metric, row.target_value);
  const percent = getPercent(status.current, target);
  const percentLabel = percent >= 500 ? '(500+%)' : `(${Math.round(percent)}%)`;
  const color = getStatusBarColor(status.meetsRequirement, percent, row.comparison);
  const mainName = getLabel(row.metric, metricOptions);

  const tooltipContent = (
    <Box sx={{ display: 'flex', flexDirection: 'column' }}>
      <Typography variant="caption" display="block" sx={{ fontWeight: 500 }}>
        {mainName}: {value} / {formatCurrencyValue(target, row.metric, timeFieldsFormat)} ({Math.round(percent)}%) {status.mainMeets ? '✓' : '✗'}
      </Typography>
      {status.subResults?.map((sub, i) => {
        const subName = getLabel(sub.metric, metricOptions);
        const subVal = formatCurrencyValue(sub.current, sub.metric, timeFieldsFormat);
        // evaluateCurrency already returns the sub-metric target in minutes
        const subTarget = formatTarget(sub.target_value, sub.metric, timeFieldsFormat);
        return (
          <Typography key={i} variant="caption" display="block">
            ↳ {subName}: {subVal} / {subTarget} ({Math.round(sub.percent)}%) {sub.meetsRequirement ? '✓' : '✗'}
          </Typography>
        );
      })}
    </Box>
  );

  const progressBar = (
    <Box sx={{ position: 'relative', width: '100%', display: 'flex', alignItems: 'center', height: '100%' }}>
      <LinearProgress sx={{ height: 20, borderRadius: 0, width: '100%' }}
        variant="determinate"
        value={Math.min(100, Math.max(0, percent))}
        color={color}
      />
      <Box sx={{ position: 'absolute', inset: 0, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
        <Typography variant="caption" sx={{ fontWeight: 500 }}>
          {value} {percentLabel}
        </Typography>
      </Box>
    </Box>
  );

  return (
    <Tooltip title={tooltipContent} disableInteractive>
      {progressBar}
    </Tooltip>
  );
}

export const CurrencyTable = ({ logbookData, currencyData, aircrafts }) => {
  const apiRef = useGridApiRef();
  const { fieldNameF, timeFieldsFormat, dateFieldsFormat } = useSettings();

  const metricOptions = useMemo(() => (
    [
      { value: "time.total_time", label: fieldNameF("total") },
      { value: "time.se_time", label: fieldNameF("se") },
      { value: "time.me_time", label: fieldNameF("me") },
      { value: "time.mcc_time", label: fieldNameF("mcc") },
      { value: "time.night_time", label: fieldNameF("night") },
      { value: "time.ifr_time", label: fieldNameF("ifr") },
      { value: "time.pic_time", label: fieldNameF("pic") },
      { value: "time.co_pilot_time", label: fieldNameF("cop") },
      { value: "time.dual_time", label: fieldNameF("dual") },
      { value: "time.instructor_time", label: fieldNameF("instr") },
      { value: "time.cc_time", label: fieldNameF("cc") },
      { value: "landings.all", label: fieldNameF("landings") },
      { value: "landings.day", label: `${fieldNameF("land_day")} ${fieldNameF("landings")}` },
      { value: "landings.night", label: `${fieldNameF("land_night")} ${fieldNameF("landings")}` },
      { value: "sim.time", label: `${fieldNameF("fstd")} ${fieldNameF("sim_time")}` },
    ]
  ), [fieldNameF]);

  const currencyResults = useMemo(() => {
    if (!currencyData || !logbookData) return new Map();
    return new Map(
      currencyData.map((row) => {
        const status = evaluateCurrency(logbookData, row, aircrafts);
        const expiry = getCurrencyExpiryForRule(logbookData, row, aircrafts);

        return [row.uuid, { status, expiry }];
      })
    );
  }, [currencyData, logbookData, aircrafts]);

  const columns = useMemo(() => (
    [
      {
        field: 'actions',
        type: 'actions',
        headerName: 'Actions',
        width: 50,
        renderHeader: () => <TableActionHeader />,
        renderCell: (params) => (
          <GridActionsCell {...params} suppressChildrenValidation>
            <EditCurrencyButton params={params} showInMenu />
            <DeleteCurrencyButton params={params} showInMenu />
          </GridActionsCell>
        ),
      },
      { field: "name", headerName: "Name", headerAlign: 'center', width: 200 },
      {
        field: "metric",
        headerName: "Metric",
        headerAlign: 'center',
        width: 200,
        renderCell: ({ row }) => <MetricCell row={row} metricOptions={metricOptions} timeFieldsFormat={timeFieldsFormat} />
      },
      {
        field: "comparison",
        headerName: "Comparison",
        headerAlign: 'center',
        align: 'center',
        width: 40,
        renderHeader: () => <CalculateOutlinedIcon />,
      },
      { field: "target_value", headerName: "Target", headerAlign: 'center', width: 80 },
      {
        field: "time_frame_combined",
        headerName: "Time Frame",
        headerAlign: 'center',
        width: 170,
        renderCell: ({ row }) => formatTimeFrame(row.time_frame, dateFieldsFormat)
      },
      { field: "filters", headerName: "Categories", headerAlign: 'center', width: 150 },
      { field: "aircraft_types", headerName: "Aircraft Types", headerAlign: 'center', width: 150 },
      {
        field: "valid_until",
        headerName: "Valid Until",
        headerAlign: 'center',
        width: 150,
        renderCell: ({ row }) => {
          const { expiry } = currencyResults.get(row.uuid) ?? {};
          return expiry ? dayjs(expiry).format(dateFieldsFormat) : '—'
        }
      },
      {
        field: "expire",
        headerName: "Expire",
        headerAlign: 'center',
        width: 150,
        renderCell: ({ row }) => <ExpireCell row={row} currencyResults={currencyResults} />
      },
      {
        field: "status",
        headerName: "Status",
        headerAlign: "center",
        width: 220,
        renderCell: ({ row }) => <StatusCell row={row} metricOptions={metricOptions} currencyResults={currencyResults} timeFieldsFormat={timeFieldsFormat} />
      }
    ]
  ), [metricOptions, currencyResults, timeFieldsFormat, dateFieldsFormat]);

  const customActions = useMemo(() => (
    <>
      <NewCurrencyButton />
      <HelpButton />
    </>
  ), []);

  return (
    <XDataGrid
      apiRef={apiRef}
      tableId="currency"
      title="Currency"
      icon={<SecurityUpdateGoodOutlinedIcon />}
      rows={currencyData}
      columns={columns}
      getRowId={(row) => row.uuid}
      getRowHeight={(params) => {
        const subMetrics = parseSubMetrics(params.model?.sub_metrics);
        return subMetrics.length > 0 ? Math.max(38, 30 + subMetrics.length * 18) : 26;
      }}
      showAggregationFooter={false}
      disableColumnMenu
      showPageTotal={false}
      customActions={customActions}
    />
  );
}

export default CurrencyTable;