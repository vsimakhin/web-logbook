import { GridActionsCellItem } from '@mui/x-data-grid';
// MUI Icons
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined';

// MUI UI elements
import Tooltip from '@mui/material/Tooltip';
// Custom components and libraries
import { useErrorNotification, useSuccessNotification } from '../../../../hooks/useAppNotifications';
import { useMutation } from '@tanstack/react-query';
import { queryClient } from '../../../../util/http/http';
import { deleteAPIKey } from '../../../../util/http/apiKeys';
import useDialogs from '../../../../hooks/useDialogs/useDialogs';

export const RevokeAPIKeyButton = ({ params }) => {
  const dialogs = useDialogs();

  const { mutateAsync: revokeKey, isError: isDeleteError, isSuccess: isDeleteSuccess, error: deleteError } = useMutation({
    mutationFn: ({ uuid }) => deleteAPIKey({ uuid }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['api-keys'] });
    },
  });
  useErrorNotification({ isError: isDeleteError, error: deleteError, fallbackMessage: 'Failed to revoke API key' });
  useSuccessNotification({ isSuccess: isDeleteSuccess, message: 'API key revoked' });

  const handleRevoke = async (key) => {
    const confirmed = await dialogs.confirm(
      `Revoke API key "${key.name}" (${key.key_prefix}...)? Integrations using it will lose access immediately.`,
      {
        title: 'Revoke API Key',
        severity: 'error',
        okText: 'Revoke',
      }
    );
    if (confirmed) {
      await revokeKey({ uuid: key.uuid });
    }
  };

  return (
    <GridActionsCellItem
      icon={<Tooltip title="Revoke API Key" disableInteractive><DeleteOutlinedIcon /></Tooltip>}
      onClick={() => handleRevoke(params.row)}
      label="Revoke API Key"
    />
  )
}

export default RevokeAPIKeyButton;