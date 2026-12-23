import { handleFetch } from './http';
import { API_URL } from '../../constants/constants';
import { getAuthToken } from '../auth';

export const fetchAPIKeys = async ({ signal }) => {
  const url = `${API_URL}/auth/api-keys`;
  const options = {
    method: 'GET',
    headers: { 'Authorization': `Bearer ${getAuthToken()}` },
    signal: signal,
  };
  return await handleFetch(url, options, 'Cannot fetch API keys');
};

export const createAPIKey = async ({ name, scope }) => {
  const url = `${API_URL}/auth/api-keys`;
  const options = {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${getAuthToken()}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name, scope }),
  };
  return await handleFetch(url, options, 'Cannot create API key');
};

export const deleteAPIKey = async ({ uuid }) => {
  const url = `${API_URL}/auth/api-keys/${uuid}`;
  const options = {
    method: 'DELETE',
    headers: { 'Authorization': `Bearer ${getAuthToken()}` },
  };
  return await handleFetch(url, options, 'Cannot revoke API key');
};
