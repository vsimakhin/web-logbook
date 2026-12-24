import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { GridActionsCell, useGridApiRef } from '@mui/x-data-grid';
// MUI UI elements
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import LinearProgress from '@mui/material/LinearProgress';
// MUI Icons
import KeyOutlinedIcon from '@mui/icons-material/KeyOutlined';
// Custom
import { fetchAPIKeys } from '../../../../util/http/apiKeys';
import { useErrorNotification } from '../../../../hooks/useAppNotifications';
import useSettings from '../../../../hooks/useSettings';
import XDataGrid from '../../../UIElements/XDataGrid/XDataGrid';
import TableActionHeader from '../../../UIElements/TableActionHeader';
import RevokeAPIKeyButton from './RevokeAPIKeyButton';
import { Typography } from '@mui/material';
import dayjs from 'dayjs';
import NewAPIKeyButton from './NewAPIKeyButton';

export const APIKeysSection = () => {
  const apiRef = useGridApiRef();

  // the saved state, not the unsaved switch on the page: the server refuses new keys until it is saved
  const { settings, isLoading: isSettingsLoading } = useSettings();
  const authEnabled = settings.auth_enabled ?? false;

  const { data: apiKeys = [], isLoading, isError, error } = useQuery({
    queryKey: ['api-keys'],
    queryFn: ({ signal }) => fetchAPIKeys({ signal }),
    staleTime: 300,
    gcTime: 300,
    refetchOnWindowFocus: true,
  });
  useErrorNotification({ isError, error, fallbackMessage: 'Cannot fetch API keys' });

  const columns = useMemo(() => [
    {
      field: 'actions',
      type: 'actions',
      headerName: 'Actions',
      width: 50,
      renderHeader: () => <TableActionHeader />,
      renderCell: (params) => (
        <GridActionsCell {...params} suppressChildrenValidation>
          <RevokeAPIKeyButton params={params} />
        </GridActionsCell>
      ),
    },
    {
      field: 'name',
      headerName: 'Name',
      headerAlign: 'center',
      flex: 1,
      minWidth: 120,
    },
    {
      field: 'key_prefix',
      headerName: 'Key',
      headerAlign: 'center',
      width: 170,
      renderCell: ({ value }) => <code>{value}...</code>,
    },
    {
      field: 'scope',
      headerName: 'Scope',
      headerAlign: 'center',
      align: 'center',
      width: 130,
      renderCell: ({ value }) => (
        <Box sx={{ display: 'flex', alignItems: 'center', height: '100%', width: '100%' }}>
          <Typography variant="body2" color={value === 'read_only' ? 'success' : 'primary'}>
            {value === 'read_only' ? 'Read-only' : 'Read & Write'}
          </Typography>
        </Box >
      ),
    },
    {
      field: 'last_used_at',
      headerName: 'Last Used',
      headerAlign: 'center',
      width: 160,
      valueGetter: (value) => (value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : 'Never'),
    },
  ], []);

  return (
    <Box sx={{ mt: 2 }}>
      {!isSettingsLoading && !authEnabled && (
        <Alert severity="info" sx={{ mb: 1 }}>
          Authentication is currently disabled, so API keys are not enforced. Enable authentication above and save the settings before creating API keys.
        </Alert>
      )}

      {isLoading && <LinearProgress sx={{ mb: 1 }} />}

      <XDataGrid
        apiRef={apiRef}
        tableId="api-keys"
        title="API Keys"
        icon={<KeyOutlinedIcon />}
        rows={apiKeys}
        columns={columns}
        rowHeight={42}
        getRowId={(row) => row.uuid}
        showAggregationFooter={false}
        disableColumnMenu
        showPageTotal={false}
        customActions={<NewAPIKeyButton authEnabled={authEnabled} />}
      />

    </Box>
  );
};

export default APIKeysSection;
