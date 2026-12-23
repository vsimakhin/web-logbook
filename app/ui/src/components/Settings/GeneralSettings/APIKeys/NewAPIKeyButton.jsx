import { useCallback } from 'react';
// MUI Icons
import AddBoxOutlinedIcon from '@mui/icons-material/AddBoxOutlined';
// MUI UI elements
import IconButton from '@mui/material/IconButton';
import Tooltip from '@mui/material/Tooltip';
// Custom components and libraries
import CreateAPIKeyModal from './CreateAPIKeyModal';
import useDialogs from '../../../../hooks/useDialogs/useDialogs';

export const NewAPIKeyButton = () => {
  const dialogs = useDialogs();

  const handleClick = useCallback(async () => {
    await dialogs.open(CreateAPIKeyModal)
  }, [dialogs]);

  return (
    <Tooltip title="New API Key">
      <IconButton onClick={handleClick}>
        <AddBoxOutlinedIcon />
      </IconButton>
    </Tooltip >
  );
};

export default NewAPIKeyButton;