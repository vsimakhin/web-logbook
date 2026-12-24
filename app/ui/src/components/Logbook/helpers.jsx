import dayjs from 'dayjs';
import { Link } from 'react-router';
import { gridDateComparator } from '@mui/x-data-grid';
// MUI Icons
import MapOutlinedIcon from '@mui/icons-material/MapOutlined';
import AttachFileOutlinedIcon from '@mui/icons-material/AttachFileOutlined';
// MUI
import Box from '@mui/material/Box';
import Typography from '@mui/material/Typography';
import Tooltip from '@mui/material/Tooltip';
import Badge from '@mui/material/Badge';
// Custom
import { formatTimeField } from '../../util/helpers';
import NumberCell from './EditCells/NumberCell';
import FlightTimeCell from './EditCells/FlightTimeCell';
import DateCell from './EditCells/DateCell';
import TextCell from './EditCells/TextCell';
import TimeCell from './EditCells/TimeCell';
import EnrouteCell from './EditCells/EnrouteCell';

export const updateNested = (object, keys, value) => {
  const [currentKey, ...rest] = keys;

  if (!rest.length) {
    return { ...object, [currentKey]: value };
  }

  return {
    ...object,
    [currentKey]: updateNested(
      object?.[currentKey] ?? {},
      rest,
      value
    ),
  };
};

export const dateWithDepartureTimeComparator = (v1, v2, cellParams1, cellParams2) => {
  const dateDiff = gridDateComparator(v1, v2);
  if (dateDiff !== 0) {
    return dateDiff;
  }

  const time1 = cellParams1?.api?.getRow?.(cellParams1.id)?.departure?.time ?? '';
  const time2 = cellParams2?.api?.getRow?.(cellParams2.id)?.departure?.time ?? '';

  if (time1 < time2) return -1;
  if (time1 > time2) return 1;
  return 0;
};

export const createDateColumn = ({ field, headerName, fieldFormat = "DD/MM/YYYY", isBulkEdit, handleRowUpdate, isImportTable, ...props }) => ({
  field: field,
  headerName: headerName,
  headerAlign: 'center',
  width: 90,
  type: 'date',
  valueGetter: (value) => (value ? dayjs(value, 'YYYY-MM-DD').toDate() : null),
  valueFormatter: (value) => (value ? dayjs(value).format(fieldFormat) : ''),
  sortComparator: dateWithDepartureTimeComparator,
  renderCell: (params) => {
    if (isBulkEdit) {
      return <DateCell params={params} callBackFunction={handleRowUpdate} />;
    }

    if (isImportTable) {
      return <Typography variant="body2">{params.formattedValue}</Typography>;
    }

    return (
      <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
        <Typography variant="body2" sx={{ color: 'primary.main' }}>
          <Link to={`/logbook/${params.row.uuid}`} style={{ textDecoration: 'none', color: 'inherit' }}>
            {params.formattedValue}
          </Link>
        </Typography>
      </Box>
    );
  },
  ...props,
})

export const createColumn = ({ field, headerName, width, ...props }) => ({
  field: field,
  headerName: headerName,
  width: width,
  headerAlign: 'center',
  align: 'center',
  ...props,
})

export const createTimeColumn = ({ field, headerName, fieldFormat = 1, isBulkEdit, handleRowUpdate, id, ...props }) => ({
  field: field,
  headerName: headerName,
  width: 55,
  headerAlign: 'center',
  align: 'center',
  type: 'time',
  valueGetter: (_value, row) => row.time[field],
  valueFormatter: (_value, row) => formatTimeField(row.time[field], fieldFormat),
  aggregation: 'sum',
  aggregationFormatter: (value) => formatTimeField(value, fieldFormat),
  ...(isBulkEdit ? {
    renderCell: (params) =>
      <FlightTimeCell id={id} params={params} callBackFunction={handleRowUpdate} fieldFormat={fieldFormat} />
  } : {}),
  ...props,
})

export const createLandingColumn = ({ field, headerName, isBulkEdit, handleRowUpdate, ...props }) => ({
  field: field,
  headerName: headerName,
  width: 57,
  headerAlign: 'center',
  align: 'center',
  type: 'number',
  valueGetter: (_value, row) => row.landings[field === "landings_day" ? "day" : "night"] !== 0 ? row.landings[field === "landings_day" ? "day" : "night"] : null,
  aggregation: 'sum',
  ...(isBulkEdit ? {
    renderCell: (params) =>
      <NumberCell params={params} id={field === "landings_day" ? "landings.day" : "landings.night"} callBackFunction={handleRowUpdate} />
  } : {}),
  ...props,
})

/**
 * Category under which a custom field is shown in the logbook table.
 * Surrounding spaces are ignored, a field without a category belongs to "Custom".
 * @param {object} field - Custom field
 * @returns {string} - Category name
 */
export const getCustomFieldCategory = (field) => field.category?.trim() || "Custom";

/**
 * Categories in use that are not one of the standard ones, ignoring spaces around the standard names
 * @param {object} customFieldsCategories - Categories from useCustomFields
 * @returns {array} - Category names
 */
export const getAdditionalCategories = ({ userDefinedCategories, defaultCategories }) => {
  const standard = new Set(defaultCategories.map(category => category.trim()));
  return userDefinedCategories.filter(category => !standard.has(category));
};

export const createCustomFieldColumns = ({ customFields, category, isBulkEdit, callBackFunction, timeFieldsFormat = 1 }) => {
  if (!customFields || !Array.isArray(customFields)) {
    return [];
  }
  return customFields
    .filter(field => getCustomFieldCategory(field) === category?.trim())
    .map(field => {
      const baseColumn = {
        field: `custom_fields.${field.uuid}`,
        headerName: field.name,
        size: 100,
        headerAlign: 'center',
        align: 'center',
        valueGetter: (_value, row) => row.custom_fields[field.uuid],
      };

      // Add time footer for duration fields
      if (field.type === 'duration') {
        baseColumn.type = 'time';
        baseColumn.aggregation = 'sum';
        baseColumn.valueFormatter = (_value, row) => formatTimeField(row.custom_fields[field.uuid] || 0, timeFieldsFormat);
        baseColumn.aggregationFormatter = (value) => formatTimeField(value, timeFieldsFormat);
      } else if (field.type === 'number') {
        baseColumn.aggregation = 'sum';
        baseColumn.type = 'number';
      }

      if (isBulkEdit) {
        if (field.type === 'duration') {
          baseColumn.renderCell = (params) => <FlightTimeCell id={`custom_fields.${field.uuid}`} params={params} callBackFunction={callBackFunction} fieldFormat={timeFieldsFormat} />
        } else if (field.type === 'number') {
          baseColumn.renderCell = (params) => <NumberCell params={params} id={`custom_fields.${field.uuid}`} callBackFunction={callBackFunction} />
        } else if (field.type === 'time') {
          baseColumn.renderCell = (params) => <TimeCell params={params} callBackFunction={callBackFunction} id={`custom_fields.${field.uuid}`} />
        } else if (field.type === 'enroute') {
          baseColumn.renderCell = (params) => <EnrouteCell params={params} callBackFunction={callBackFunction} id={`custom_fields.${field.uuid}`} />
        }
        else {
          baseColumn.renderCell = (params) => <TextCell params={params} callBackFunction={callBackFunction} id={`custom_fields.${field.uuid}`} />
        }
      }
      return baseColumn;
    })
}

export const createHasTrackColumn = ({ field, width = 20, headerAlign = 'center', align = 'center', ...props }) => ({
  field: field,
  headerName:
    <Tooltip title="Shows an icon if a flight record has a track attached">
      <MapOutlinedIcon fontSize="small" />
    </Tooltip>,
  width: width,
  headerAlign: headerAlign,
  align: align,
  type: 'boolean',
  valueGetter: (_value, row) => row.has_track,
  ...props,
})

export const createHasAttachmentColumn = ({ field, width = 20, headerAlign = 'center', align = 'center', ...props }) => ({
  field: field,
  headerName:
    <Tooltip title="Shows an icon with a badge indicating the number of attachments">
      <AttachFileOutlinedIcon fontSize="small" />
    </Tooltip>,
  width: width,
  headerAlign: headerAlign,
  align: align,
  type: 'boolean',
  valueGetter: (_value, row) => row.attachments_count,
  renderCell: (params) => (
    params.row.attachments_count > 0 ?
      <Badge badgeContent={params.row.attachments_count}>
        <AttachFileOutlinedIcon fontSize="16" />
      </Badge>
      : ""
  ),
  ...props,
})

/**
 * Keep only the first column of each field. Standard headers can have the same custom name,
 * so a custom field can match several categories.
 * @param {array} columns - Columns, each with a `field`
 * @returns {array} - Columns with unique fields
 */
export const removeDuplicateColumns = (columns) => {
  const byField = new Map();
  columns.forEach(column => {
    if (!byField.has(column.field)) byField.set(column.field, column);
  });
  return [...byField.values()];
};

/**
 * Keep each field only in its first column group (the data grid fails if a field is in two groups)
 * @param {array} groups - Column groups, each with `children`
 * @returns {array} - Column groups without repeated fields and without empty groups
 */
export const removeDuplicateGroupFields = (groups) => {
  const seen = new Set();
  return groups
    .map(group => {
      const children = group.children.filter(({ field }) => !seen.has(field));
      children.forEach(({ field }) => seen.add(field));
      return { ...group, children };
    })
    .filter(group => group.children.length > 0);
};

/**
 * Resolve which logbook columns are visible, and in which order.
 * Columns that are neither saved nor hidden (e.g. a new custom field) are added after the saved ones.
 * @param {array} columns - All columns in their default order, each with a `field`
 * @param {array} savedOrder - Fields of the saved layout (logbook_profile.table_columns)
 * @param {array} hiddenColumns - Fields removed by the pilot (logbook_profile.table_hidden_columns)
 * @returns {array} - Visible columns
 */
export const resolveVisibleColumns = (columns, savedOrder, hiddenColumns) => {
  const hidden = new Set(hiddenColumns);
  const saved = new Set(savedOrder);
  const byField = new Map(columns.map(column => [column.field, column]));

  return [
    ...savedOrder.filter(field => byField.has(field)).map(field => byField.get(field)),
    ...columns.filter(column => !saved.has(column.field)),
  ].filter(column => !hidden.has(column.field));
};

export const getCustomFieldColumnsForGrouping = (customFields, category) => {
  if (!customFields || !Array.isArray(customFields)) {
    return [];
  }
  return customFields
    .filter(field => getCustomFieldCategory(field) === category?.trim())
    .map(field => ({ field: `custom_fields.${field.uuid}` }))
}