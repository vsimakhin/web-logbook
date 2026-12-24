import { render, screen, fireEvent, within } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import CurrencyTable from './CurrencyTable';
import useSettings from '../../hooks/useSettings';

vi.mock('../../hooks/useSettings', () => ({ default: vi.fn() }));

// The real grid virtualizes columns, and jsdom has no layout. This one renders every cell with the real renderCell.
vi.mock('../UIElements/XDataGrid/XDataGrid', () => ({
  default: ({ rows, columns }) => (
    <div>
      {rows.map((row) => columns.filter(({ type }) => type !== 'actions').map(({ field, renderCell }) => (
        <div key={`${row.uuid}-${field}`} data-testid={`${row.uuid}-${field}`}>
          {renderCell ? renderCell({ row }) : row[field]}
        </div>
      )))}
    </div>
  ),
}));

const makeRule = (overrides = {}) => ({
  uuid: 'rule',
  name: 'Rule',
  metric: 'time.total_time',
  comparison: '>=',
  target_value: 10,
  time_frame: { unit: 'all_time', value: 0, since: '' },
  filters: '',
  aircraft_types: '',
  sub_metrics: '',
  ...overrides,
});

const makeSubMetrics = (metric, targetValue) => JSON.stringify([
  { id: '1', metric, comparison: '>=', target_value: targetValue },
]);

const flights = [{
  date: '2026-01-10',
  aircraft: { reg_name: 'REG', model: 'C172' },
  time: { total_time: 300, pic_time: 90 },
  landings: { day: 2, night: 0 },
}];

const mockTimeFormat = (timeFieldsFormat) => useSettings.mockReturnValue({
  fieldNameF: (id) => id,
  timeFieldsFormat,
  dateFieldsFormat: 'DD/MM/YYYY',
});

const renderTable = (rules, logbookData) => render(
  <CurrencyTable logbookData={logbookData} currencyData={rules} aircrafts={[]} />
);

const openStatusTooltip = async () => {
  fireEvent.mouseOver(within(screen.getByTestId('rule-status')).getByRole('progressbar'));
  return screen.findByRole('tooltip');
};

describe('CurrencyTable cells', () => {
  beforeEach(() => {
    mockTimeFormat(1);
  });

  describe('empty logbook', () => {
    it.each([
      ['time', 'time.total_time', 'days', '00:00 (0%)'],
      ['simulator time', 'sim.time', 'days', '00:00 (0%)'],
      ['landings', 'landings.all', 'days', '0 (0%)'],
      ['landings in calendar months', 'landings.day', 'calendar_months', '0 (0%)'],
      ['landings of all time', 'landings.night', 'all_time', '0 (0%)'],
    ])('renders a %s rule with 0 and without expiry', (_, metric, unit, status) => {
      renderTable([makeRule({ metric, time_frame: { unit, value: 90, since: '' } })], []);

      expect(within(screen.getByTestId('rule-status')).getByText(status)).toBeInTheDocument();
      expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0');
      expect(screen.getByTestId('rule-valid_until')).toHaveTextContent('—');
      expect(screen.getByTestId('rule-expire')).toHaveTextContent('—');
    });

    it.each([
      ['>=', 10, '00:00 / 10:00 (0%) ✗', 'Error'],
      ['<', 10, '00:00 / 10:00 (0%) ✓', 'Success'],
      ['<=', 10, '00:00 / 10:00 (0%) ✓', 'Success'],
      ['=', 0, '00:00 / 00:00 (0%) ✓', 'Success'],
    ])('shows a mark and a bar colour that agree for %s %i', async (comparison, target_value, text, color) => {
      renderTable([makeRule({ comparison, target_value })], []);

      expect(screen.getByRole('progressbar').className).toContain(`color${color}`);
      expect(await openStatusTooltip()).toHaveTextContent(`total: ${text}`);
    });

    it('lists the sub-metrics in the tooltip', async () => {
      renderTable([makeRule({ metric: 'landings.all', target_value: 3, sub_metrics: makeSubMetrics('time.pic_time', '3') })], []);

      const tooltip = await openStatusTooltip();
      expect(tooltip).toHaveTextContent('landings: 0 / 3 (0%) ✗');
      expect(tooltip).toHaveTextContent('↳ pic: 00:00 / 03:00 (0%) ✗');
    });
  });

  it('renders a rule as not met while the logbook data is missing', () => {
    renderTable([makeRule()], null);

    expect(screen.getByTestId('rule-status')).toHaveTextContent('00:00 (0%)');
  });

  describe('sub-metric target', () => {
    // [stored hours, time format, expected target, expected current value of 90 minutes]
    it.each([
      ['3', 1, '03:00', '01:30'],
      ['3', 2, '3:00', '1:30'],
      ['3', 3, '3.0', '1.5'],
      ['1.5', 1, '01:30', '01:30'],
      ['1.1', 1, '01:06', '01:30'], // 1.1 * 60 = 66.00000000000001
    ])('shows %s hours in time format %i as %s in both cells', async (hours, format, target, current) => {
      mockTimeFormat(format);
      renderTable([makeRule({ sub_metrics: makeSubMetrics('time.pic_time', hours) })], flights);

      expect(screen.getByText(`↳ pic >= ${target}`)).toBeInTheDocument();
      expect(await openStatusTooltip()).toHaveTextContent(`↳ pic: ${current} / ${target} (`);
    });

    it.each([
      [1, '00:00'],
      [2, '0:00'],
      [3, '0.0'],
    ])('shows a zero target in time format %i as %s in both cells', async (format, zero) => {
      mockTimeFormat(format);
      renderTable([makeRule({ sub_metrics: makeSubMetrics('time.pic_time', '0') })], []);

      expect(screen.getByText(`↳ pic >= ${zero}`)).toBeInTheDocument();
      expect(await openStatusTooltip()).toHaveTextContent(`↳ pic: ${zero} / ${zero} (0%) ✓`);
    });

    it('shows a landings target as a count in both cells', async () => {
      renderTable([makeRule({ sub_metrics: makeSubMetrics('landings.day', '3') })], flights);

      expect(screen.getByText('↳ land_day landings >= 3')).toBeInTheDocument();
      expect(await openStatusTooltip()).toHaveTextContent('↳ land_day landings: 2 / 3 (67%) ✗');
    });
  });
});
