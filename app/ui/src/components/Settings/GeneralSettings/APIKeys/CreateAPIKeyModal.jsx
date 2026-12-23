import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
// MUI UI elements
import Alert from '@mui/material/Alert';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Dialog from '@mui/material/Dialog';
import FormControlLabel from '@mui/material/FormControlLabel';
import Grid from '@mui/material/Grid';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import Switch from '@mui/material/Switch';
import Tooltip from '@mui/material/Tooltip';
// MUI Icons
import ContentCopyOutlinedIcon from '@mui/icons-material/ContentCopyOutlined';
import DisabledByDefaultOutlinedIcon from '@mui/icons-material/DisabledByDefaultOutlined';
import SaveOutlinedIcon from '@mui/icons-material/SaveOutlined';
// Custom
import CardHeader from '../../../UIElements/CardHeader';
import TextField from '../../../UIElements/TextField';
import { createAPIKey } from '../../../../util/http/apiKeys';
import { queryClient } from '../../../../util/http/http';
import { useErrorNotification, useSuccessNotification } from '../../../../hooks/useAppNotifications';

const CloseDialogButton = ({ onClose }) => {
  return (
    <Tooltip title="Close">
      <IconButton size="small" onClick={onClose}>
        <DisabledByDefaultOutlinedIcon />
      </IconButton>
    </Tooltip>
  );
};

export const CreateAPIKeyModal = ({ open, onClose }) => {
  const [name, setName] = useState('');
  const [readOnly, setReadOnly] = useState(false);
  const [createdKey, setCreatedKey] = useState('');
  const [copied, setCopied] = useState(false);

  const { mutateAsync, isPending, isError, isSuccess, error } = useMutation({
    mutationFn: () => createAPIKey({
      name: name.trim(),
      scope: readOnly ? 'read_only' : 'read_write',
    }),
    onSuccess: async (res) => {
      setCreatedKey(res?.data ?? '');
      await queryClient.invalidateQueries({ queryKey: ['api-keys'] });
    },
  });
  useErrorNotification({ isError, error, fallbackMessage: 'Failed to create API key' });
  useSuccessNotification({ isSuccess, message: 'API key created' });

  const handleClose = () => {
    setName('');
    setReadOnly(false);
    setCreatedKey('');
    setCopied(false);
    onClose();
  };

  const handleCreate = async (e) => {
    if (e) e.preventDefault();
    if (!name.trim() || isPending) return;
    await mutateAsync();
  };

  const handleCopy = async () => {
    if (!createdKey) return;
    await navigator.clipboard.writeText(createdKey);
    setCopied(true);
  };

  return (
    <Dialog open={open} onClose={handleClose} fullWidth maxWidth="sm">
      <Card variant="outlined" sx={{ m: 2 }}>
        <CardContent>
          <CardHeader
            title="Create API Key"
            action={
              <>
                {!createdKey && (
                  <Tooltip title="Create">
                    <IconButton size="small" onClick={handleCreate} disabled={isPending || !name.trim()}>
                      <SaveOutlinedIcon />
                    </IconButton>
                  </Tooltip>
                )}
                <CloseDialogButton onClose={handleClose} />
              </>
            }
          />

          {!createdKey ? (
            <form onSubmit={handleCreate}>
              <Grid container spacing={1}>
                <TextField
                  gsize={{ xs: 12, sm: 12 }}
                  id="api_key_name"
                  label="Name"
                  tooltip="API KeyName"
                  handleChange={(_, value) => setName(value)}
                  value={name}
                  required
                  autoFocus
                />
                <Grid size={{ xs: 12, sm: 12 }}>
                  <FormControlLabel
                    control={
                      <Switch
                        checked={readOnly}
                        onChange={(e) => setReadOnly(e.target.checked)}
                      />
                    }
                    label="Read-only (GET requests only)"
                  />
                </Grid>
              </Grid>
            </form>
          ) : (
            <Grid container spacing={1}>
              <Grid size={{ xs: 12, sm: 12 }}>
                <Alert severity="warning">
                  Copy this key now. For security, it will not be shown again.
                </Alert>
              </Grid>
              <TextField
                gsize={{ xs: 12, sm: 12 }}
                id="api_key_value"
                label="API Key"
                tooltip="API Key"
                handleChange={() => { }}
                value={createdKey}
                slotProps={{
                  input: {
                    readOnly: true,
                    endAdornment: (
                      <InputAdornment position="end">
                        <Tooltip title={copied ? 'Copied' : 'Copy'}>
                          <IconButton onClick={handleCopy} edge="end" aria-label="copy api key">
                            <ContentCopyOutlinedIcon fontSize="small" />
                          </IconButton>
                        </Tooltip>
                      </InputAdornment>
                    ),
                  },
                }}
              />
            </Grid>
          )}
        </CardContent>
      </Card>
    </Dialog>
  );
};

export default CreateAPIKeyModal;
