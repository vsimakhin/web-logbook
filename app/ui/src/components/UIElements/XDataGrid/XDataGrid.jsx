import { useMemo, useDeferredValue, useEffect } from 'react';
import { DataGrid } from '@mui/x-data-grid';
import { useLocalStorageState, CODEC_JSON } from '../../../hooks/useLocalStorageState';
import dayjs from 'dayjs';
import isSameOrAfter from 'dayjs/plugin/isSameOrAfter';
import isSameOrBefore from 'dayjs/plugin/isSameOrBefore';
import XPagination from './XPagination';
import XFooter from './XFooter';
import XToolbar from './XToolbar';
import XToolbarColumnsPanel from './XToolbarColumnsPanel';
import XToolbarFilterPanel from './XToolbarFilterPanel';
import { FilterProvider, useFilter } from './FilterContext';
import Box from '@mui/material/Box';
import { styled } from '@mui/material/styles';

dayjs.extend(isSameOrAfter);
dayjs.extend(isSameOrBefore);

const defaultPageSizeOptions = [5, 10, 15, 20, 25, 50, 75, 100, { value: -1, label: 'All' }]
const defaultPageSize = defaultPageSizeOptions[3]

const StyledDataGrid = styled(DataGrid)(({ theme }) => {
  const isLight = theme.palette.mode === 'light';

  return {
    border: 0,
    backgroundColor: theme.palette.background.paper,
    color: isLight ? 'rgba(0,0,0,0.85)' : 'rgba(255,255,255,0.85)',
    fontFamily: [
      '-apple-system',
      'BlinkMacSystemFont',
      '"Segoe UI"',
      'Roboto',
      '"Helvetica Neue"',
      'Arial',
      'sans-serif',
      '"Apple Color Emoji"',
      '"Segoe UI Emoji"',
      '"Segoe UI Symbol"',
    ].join(','),
    WebkitFontSmoothing: 'auto',
    letterSpacing: 'normal',

    // Column header container
    '& .MuiDataGrid-columnsContainer': {
      backgroundColor: theme.palette.background.paper,
      borderBottom: `1px solid ${isLight ? '#e0e0e0' : '#303030'}`,
    },

    // Column headers
    '& .MuiDataGrid-columnHeader': {
      borderRight: `1px solid ${isLight ? '#e0e0e0' : '#303030'}`,
      fontWeight: 600,
      backgroundColor: theme.palette.background.paper,

    },

    '& .MuiDataGrid-filler': {
      backgroundColor: `${theme.palette.background.paper} !important`,
    },

    // Toolbar
    '& .MuiDataGrid-toolbar': {
      backgroundColor: theme.palette.background.paper,
    },

    // Cells
    '& .MuiDataGrid-cell': {
      borderRight: `1px solid ${isLight ? '#e0e0e0' : '#303030'}`,
      borderBottom: `1px solid ${isLight ? '#e0e0e0' : '#303030'}`,
      color: isLight ? 'rgba(0,0,0,0.87)' : 'rgba(255,255,255,0.65)',
      backgroundColor: theme.palette.background.paper,
    },

    '& .MuiDataGrid-columnSeparator': {
      color: isLight ? '#e0e0e0' : '#303030',
    },

    // Row hover effect
    '& .MuiDataGrid-row:hover, & .MuiDataGrid-row:hover .MuiDataGrid-cell': {
      backgroundColor: isLight
        ? 'rgba(0, 0, 0, 0.08) !important' // slightly darker than row bg
        : 'rgba(255, 255, 255, 0.08) !important',
    },

    // Pagination items
    '& .MuiPaginationItem-root': {
      borderRadius: 0,
    },

    // Sort icons / checkbox colors
    '& .MuiDataGrid-columnHeader:focus, & .MuiDataGrid-cell:focus': {
      outline: 'none',
    },

    '& .MuiDataGrid-row.Mui-selected, & .MuiDataGrid-row.Mui-selected .MuiDataGrid-cell': {
      backgroundColor: isLight
        ? 'rgba(0, 0, 0, 0.12) !important' // slightly darker than row bg
        : 'rgba(255, 255, 255, 0.12) !important',
    },
    '& .MuiDataGrid-row.Mui-selected:hover, & .MuiDataGrid-row.Mui-selected:hover .MuiDataGrid-cell': {
      backgroundColor: isLight
        ? 'rgba(0, 0, 0, 0.12) !important' // slightly darker than row bg
        : 'rgba(255, 255, 255, 0.12) !important',
    },
  };
});


const XDataGridContent = ({ apiRef, tableId, rows, columns, ...props }) => {
  const [paginationModel, setPaginationModel] = useLocalStorageState(`${tableId}-pagination`, { pageSize: defaultPageSize, page: 0 }, { codec: CODEC_JSON });
  const [columnsState, setColumnsState] = useLocalStorageState(`${tableId}-columns`, {}, { codec: CODEC_JSON });
  const [sortModel, setSortModel] = useLocalStorageState(`${tableId}-sorting`, [], { codec: CODEC_JSON });

  const { filterModel, quickFilterModel, setQuickFilterModel } = useFilter();
  const deferredFilterModel = useDeferredValue(filterModel);

  useEffect(() => {
    if (!apiRef.current) return;

    const save = () => {
      // eslint-disable-next-line no-unused-vars
      const { orderedFields, ...rest } = apiRef.current.exportState().columns;
      setColumnsState(rest);
    };

    const unsubscribes = [
      apiRef.current.subscribeEvent('columnWidthChange', save),
      apiRef.current.subscribeEvent('columnVisibilityModelChange', save),
      apiRef.current.subscribeEvent('columnOrderChange', save),
      apiRef.current.subscribeEvent('debouncedResize', save),
    ];

    return () => {
      unsubscribes.forEach(unsub => unsub());
    };
  }, [apiRef, setColumnsState]);

  const columnMap = useMemo(() => {
    const map = new Map();
    columns.forEach(col => map.set(col.field, col));
    return map;
  }, [columns]);

  const filteredRows = useMemo(() => {
    if (!rows) return;
    if (!deferredFilterModel.items.length) {
      return rows;
    }

    return rows.filter((row) => {
      return deferredFilterModel.items.every((filter) => {
        const { field, operator, value } = filter;
        const column = columnMap.get(field);
        if (!column) return true;

        const rowValue = column.valueGetter ? column.valueGetter(row[field], row) : row[field];
        const type = column.columnType || column.type;

        const hasRowValue = rowValue !== null && rowValue !== undefined && rowValue !== '';

        if (operator === 'contains') {
          return String(rowValue || '').toLowerCase().includes(String(value).toLowerCase());
        }

        if (operator === 'equals') {
          if (type === 'boolean') {
            return !!rowValue === !!value;
          }
          if (type === 'autocomplete') {
            const tags = rowValue.split(',').map((item) => item.trim()).filter(Boolean);
            const selectedTags = Array.isArray(value) ? value : value.split(',').map((item) => item.trim()).filter(Boolean);
            return selectedTags.every((tag) => tags.includes(tag));
          }
          return rowValue === value;
        }

        if (operator === '>=' || operator === '<=') {
          if (!hasRowValue) return false;

          if (type === 'number') {
            const v = Number(value);
            const rv = Number(rowValue);
            return operator === '>=' ? rv >= v : rv <= v;
          }

          if (type === 'date') {
            const v = dayjs(value);
            const rv = dayjs(rowValue);
            return operator === '>=' ? rv.isSameOrAfter(v, 'day') : rv.isSameOrBefore(v, 'day');
          }

          if (type === 'time') {
            const v = Number(value);
            const rv = Number(rowValue);
            return operator === '>=' ? rv >= v : rv <= v;
          }
        }

        return true;
      });
    });
  }, [rows, deferredFilterModel, columnMap]);

  useEffect(() => {
    if (props.onFilteredRowsChange) {
      props.onFilteredRowsChange(filteredRows);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [filteredRows, props.onFilteredRowsChange]);

  const slots = useMemo(() => ({
    footer: XFooter,
    toolbar: XToolbar,
    columnsPanel: XToolbarColumnsPanel,
    filterPanel: XToolbarFilterPanel,
  }), []);

  // if pageSize is not in pageSizeOptions, add it
  if (props.pageSizeOptions && !props.pageSizeOptions.includes(paginationModel.pageSize)) {
    props.pageSizeOptions.push(paginationModel.pageSize);
    // sort pageSizeOptions
    props.pageSizeOptions.sort((a, b) => a - b);
  }

  const mergedColumnsState = useMemo(() => {
    // eslint-disable-next-line no-unused-vars
    const { orderedFields, ...stored } = columnsState || {};

    if (!props.customColumnVisibilityModel) {
      return columnsState;
    }

    return {
      ...stored,
      columnVisibilityModel: {
        ...props.customColumnVisibilityModel,
        ...(stored.columnVisibilityModel || {}),
      },
    };
  }, [columnsState, props.customColumnVisibilityModel]);

  const columnsOrderKey = useMemo(() => columns.map(c => c.field).join('|'), [columns]);

  useEffect(() => {
    const api = apiRef.current;
    if (!api?.setColumnIndex) return;

    columns.forEach((col, index) => api.setColumnIndex(col.field, index));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [columnsOrderKey, apiRef]);

  return (
    <Box sx={{ borderRadius: 1, border: '1px solid', borderColor: 'divider' }}>
      <StyledDataGrid
        sx={{
          '& .MuiDataGrid-cell': { px: 0.5 },
          '& .MuiDataGrid-columnHeaderTitle': { px: 0.1 },
          ...props.customSx,
        }}
        key={tableId}
        apiRef={apiRef}
        rows={filteredRows}
        columns={columns}
        filterModel={quickFilterModel} // only for quick filter
        onFilterModelChange={setQuickFilterModel}
        rowHeight={38}
        density="compact"
        initialState={{ columns: mergedColumnsState, ...props.initialState }}
        // sorting
        sortModel={sortModel || []}
        onSortModelChange={setSortModel}
        // pagination
        paginationModel={paginationModel}
        onPaginationModelChange={setPaginationModel}
        // filtering
        pageSizeOptions={props.pageSizeOptions || [5, 10, 15, 20, 25, 50, 75, 100, { value: -1, label: 'All' }]}
        slots={slots}
        slotProps={{
          basePagination: {
            material: {
              ActionsComponent: XPagination,
            },
          },
          footer: {
            fieldIdTotalLabel: props.footerFieldIdTotalLabel,
            showAggregationFooter: props.showAggregationFooter,
            showPagination: props.showPagination,
            showPageTotal: props.showPageTotal,
            showPreviousPagesTotal: props.showPreviousPagesTotal,
            initialValues: props.initialValues,
            footerEmptyTimeFieldFormat: props.footerEmptyTimeFieldFormat,
          },
          toolbar: {
            initialColumns: columns,
            customActions: props.customActions,
            title: props.title,
            icon: props.icon,
            filterTimeFieldFormat: props.filterTimeFieldFormat
          },
        }}
        showToolbar
        {...props}
      />
    </Box>
  );
};

export const XDataGrid = (props) => (
  <FilterProvider storageKey={props.tableId}>
    <XDataGridContent {...props} />
  </FilterProvider>
);

export default XDataGrid;