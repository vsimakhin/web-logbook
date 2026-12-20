import { describe, it, expect } from 'vitest';
import { dateWithDepartureTimeComparator, createDateColumn } from './helpers';

const makeCellParams = (id, departureTime) => ({
  id,
  api: {
    getRow: () => ({
      uuid: id,
      departure: departureTime !== undefined ? { time: departureTime } : undefined,
    }),
  },
});

describe('Logbook helpers', () => {
  describe('dateWithDepartureTimeComparator', () => {
    it('sorts by date when dates differ', () => {
      const d1 = new Date('2012-09-20T00:00:00');
      const d2 = new Date('2012-09-21T00:00:00');

      expect(dateWithDepartureTimeComparator(d1, d2, makeCellParams('1', '1200'), makeCellParams('2', '0400'))).toBe(-1);
      expect(dateWithDepartureTimeComparator(d2, d1, makeCellParams('2', '0400'), makeCellParams('1', '1200'))).toBe(1);
    });

    it('breaks same-date ties using departure.time', () => {
      const d = new Date('2012-09-21T00:00:00');

      expect(dateWithDepartureTimeComparator(d, d, makeCellParams('1', '0458'), makeCellParams('2', '0744'))).toBe(-1);
      expect(dateWithDepartureTimeComparator(d, d, makeCellParams('2', '0744'), makeCellParams('1', '0458'))).toBe(1);
      expect(dateWithDepartureTimeComparator(d, d, makeCellParams('1', '0458'), makeCellParams('2', '0458'))).toBe(0);
    });

    it('handles missing departure time and nil dates', () => {
      const d = new Date('2012-09-21T00:00:00');

      expect(dateWithDepartureTimeComparator(d, d, makeCellParams('1', undefined), makeCellParams('2', '0458'))).toBe(-1);
      expect(dateWithDepartureTimeComparator(null, d, makeCellParams('1', ''), makeCellParams('2', '0458'))).toBe(-1);
      expect(dateWithDepartureTimeComparator(d, null, makeCellParams('1', '0458'), makeCellParams('2', ''))).toBe(1);
    });
  });

  describe('createDateColumn', () => {
    it('attaches dateWithDepartureTimeComparator as sortComparator', () => {
      const col = createDateColumn({ field: 'date', headerName: 'Date' });
      expect(col.sortComparator).toBe(dateWithDepartureTimeComparator);
    });
  });
});
