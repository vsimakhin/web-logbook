import { describe, it, expect } from 'vitest';
import {
  parseSubMetrics,
  getFlightMetricValue,
  evaluateCurrency,
  getCurrencyExpiryForRule,
  formatCurrencyValue,
  getStatusBarColor,
} from './helpers';

describe('Currency helpers', () => {
  describe('parseSubMetrics', () => {
    it('returns empty array for empty inputs', () => {
      expect(parseSubMetrics(null)).toEqual([]);
      expect(parseSubMetrics(undefined)).toEqual([]);
      expect(parseSubMetrics('')).toEqual([]);
      expect(parseSubMetrics('invalid json')).toEqual([]);
    });

    it('returns array as is if already array', () => {
      const arr = [{ metric: 'time.pic_time', target_value: 100 }];
      expect(parseSubMetrics(arr)).toEqual(arr);
    });

    it('parses valid JSON string', () => {
      const sub = [{ id: '1', metric: 'time.pic_time', comparison: '>=', target_value: 100 }];
      expect(parseSubMetrics(JSON.stringify(sub))).toEqual(sub);
    });
  });

  describe('getFlightMetricValue', () => {
    const flight = {
      time: {
        total_time: 180,
        pic_time: 180,
        cc_time: 180,
      },
      landings: {
        day: 2,
        night: 1,
      },
    };

    it('extracts time metrics in minutes', () => {
      expect(getFlightMetricValue(flight, 'time.total_time')).toBe(180);
      expect(getFlightMetricValue(flight, 'time.pic_time')).toBe(180);
      expect(getFlightMetricValue(flight, 'time.cc_time')).toBe(180);
    });

    it('extracts combined landings', () => {
      expect(getFlightMetricValue(flight, 'landings.all')).toBe(3);
      expect(getFlightMetricValue(flight, 'landings.day')).toBe(2);
      expect(getFlightMetricValue(flight, 'landings.night')).toBe(1);
    });

    it('returns 0 for missing fields or nil flight', () => {
      expect(getFlightMetricValue(null, 'time.pic_time')).toBe(0);
      expect(getFlightMetricValue(flight, 'time.ifr_time')).toBe(0);
    });
  });

  describe('evaluateCurrency with sub-metrics', () => {
    const flights = [
      {
        date: '2026-05-10',
        aircraft: { reg_name: 'OK-ABC' },
        time: {
          total_time: 120,
          pic_time: 120,
          cc_time: 120,
        },
      },
      {
        date: '2026-05-15',
        aircraft: { reg_name: 'OK-ABC' },
        time: {
          total_time: 60,
          pic_time: 60,
          cc_time: 60,
        },
      },
      {
        date: '2026-05-20',
        aircraft: { reg_name: 'OK-ABC' },
        time: {
          total_time: 180,
          pic_time: 180,
          cc_time: 0,
        },
      },
    ];

    it('evaluates single metric currency correctly', () => {
      const rule = {
        metric: 'time.cc_time',
        comparison: '>=',
        target_value: 3,
        time_frame: { unit: 'all_time' },
        filters: '',
      };
      const result = evaluateCurrency(flights, rule, []);
      expect(result.current).toBe(180);
      expect(result.meetsRequirement).toBe(true);
      expect(result.subResults).toEqual([]);
    });

    it('evaluates sub-metric tied to main metric ', () => {
      const rule = {
        metric: 'time.cc_time',
        comparison: '>=',
        target_value: 3,
        time_frame: { unit: 'all_time' },
        filters: '',
        sub_metrics: JSON.stringify([
          {
            id: 'sub_pic',
            metric: 'time.pic_time',
            comparison: '>=',
            target_value: 3,
          },
        ]),
      };

      const result = evaluateCurrency(flights, rule, []);
      expect(result.current).toBe(180);
      expect(result.mainMeets).toBe(true);
      expect(result.subResults.length).toBe(1);
      expect(result.subResults[0].current).toBe(180);
      expect(result.subResults[0].meetsRequirement).toBe(true);
      expect(result.meetsRequirement).toBe(true);
    });

    it('fails overall requirement when sub-metric target is not met', () => {
      const rule = {
        metric: 'time.cc_time',
        comparison: '>=',
        target_value: 3,
        time_frame: { unit: 'all_time' },
        filters: '',
        sub_metrics: JSON.stringify([
          {
            id: 'sub_pic',
            metric: 'time.pic_time',
            comparison: '>=',
            target_value: 4,
          },
        ]),
      };

      const result = evaluateCurrency(flights, rule, []);
      expect(result.current).toBe(180);
      expect(result.mainMeets).toBe(true);
      expect(result.subResults[0].current).toBe(180);
      expect(result.subResults[0].meetsRequirement).toBe(false);
      expect(result.meetsRequirement).toBe(false);
    });
  });

  describe('evaluateCurrency without flights', () => {
    const makeEmptyRule = (overrides) => ({
      metric: 'time.total_time',
      comparison: '>=',
      target_value: 3,
      time_frame: { unit: 'days', value: 90 },
      filters: 'SEP',
      ...overrides,
    });

    it.each([
      ['>=', 3, false],
      ['>', 0, false],
      ['=', 0, true],
      ['<', 3, true],
      ['<=', 3, true],
    ])('evaluates an empty logbook for %s %i as met: %s', (comparison, target_value, meets) => {
      const result = evaluateCurrency([], makeEmptyRule({ comparison, target_value }), []);
      expect(result.current).toBe(0);
      expect(result.mainMeets).toBe(meets);
      expect(result.meetsRequirement).toBe(meets);
      expect(result.subResults).toEqual([]);
    });

    it('evaluates sub-metrics of an empty logbook', () => {
      const rule = makeEmptyRule({
        comparison: '<',
        sub_metrics: JSON.stringify([
          { id: '1', metric: 'time.pic_time', comparison: '>=', target_value: '3' },
          { id: '2', metric: 'landings.all', comparison: '<', target_value: '5' },
        ]),
      });
      const result = evaluateCurrency([], rule, []);
      expect(result.mainMeets).toBe(true);
      expect(result.meetsRequirement).toBe(false);
      expect(result.subResults).toMatchObject([
        { id: '1', current: 0, target_value: 180, percent: 0, meetsRequirement: false },
        { id: '2', current: 0, percent: 0, meetsRequirement: true },
      ]);
    });

    it('gives the same result as a logbook without qualifying flights', () => {
      const rule = makeEmptyRule({
        sub_metrics: JSON.stringify([{ id: '1', metric: 'time.pic_time', comparison: '>=', target_value: '3' }]),
      });
      const oldFlights = [{ date: '2000-01-01', aircraft: {}, time: { total_time: 600, pic_time: 600 } }];
      expect(evaluateCurrency([], rule, [])).toEqual(evaluateCurrency(oldFlights, rule, []));
    });

    it('returns null when the logbook data is missing', () => {
      expect(evaluateCurrency(null, makeEmptyRule(), [])).toBeNull();
      expect(evaluateCurrency(undefined, makeEmptyRule(), [])).toBeNull();
    });
  });

  describe('getStatusBarColor', () => {
    it('returns success when meetsRequirement is true', () => {
      expect(getStatusBarColor(true, 100, '>=')).toBe('success');
      expect(getStatusBarColor(true, 50, '>=')).toBe('success');
    });

    it('returns warning or error when meetsRequirement is false', () => {
      expect(getStatusBarColor(false, 80, '>=')).toBe('warning');
      expect(getStatusBarColor(false, 50, '>=')).toBe('error');
    });
  });

  describe('formatCurrencyValue', () => {
    it('formats time values to HH:MM', () => {
      expect(formatCurrencyValue(180, 'time.pic_time', 1)).toBe('03:00');
      expect(formatCurrencyValue(60, 'time.cc_time', 1)).toBe('01:00');
    });

    it.each([
      [1, '00:00'],
      [2, '0:00'],
      [3, '0.0'],
    ])('formats zero time in format %i as %s', (format, expected) => {
      expect(formatCurrencyValue(0, 'time.pic_time', format)).toBe(expected);
      expect(formatCurrencyValue(0, 'sim.time', format)).toBe(expected);
    });

    it('formats landings as integer', () => {
      expect(formatCurrencyValue(3, 'landings.all')).toBe(3);
      expect(formatCurrencyValue(0, 'landings.all')).toBe(0);
    });
  });

  describe('evaluateCurrency with aircraft_types and filters', () => {
    const aircrafts = [
      { reg: 'OK-ABC', model: 'C172', category: 'SEP' },
      { reg: 'OK-DEF', model: 'PA28', category: 'SEP' },
      { reg: 'OK-GHI', model: 'PA34', category: 'MEP' },
    ];
    const flights = [
      { date: '2026-05-10', aircraft: { reg_name: 'OK-ABC', model: 'C172' }, time: { total_time: 60 } },
      { date: '2026-05-11', aircraft: { reg_name: 'OK-DEF', model: 'PA28' }, time: { total_time: 120 } },
      { date: '2026-05-12', aircraft: { reg_name: 'OK-GHI', model: 'PA34' }, time: { total_time: 180 } },
    ];

    it('filters by aircraft_types alone (case-insensitive)', () => {
      const rule = {
        metric: 'time.total_time',
        comparison: '>=',
        target_value: 1,
        time_frame: { unit: 'all_time' },
        filters: '',
        aircraft_types: 'c172',
      };
      const result = evaluateCurrency(flights, rule, aircrafts);
      expect(result.current).toBe(60);
      expect(result.meetsRequirement).toBe(true);
    });

    it('filters by multiple aircraft_types', () => {
      const rule = {
        metric: 'time.total_time',
        comparison: '>=',
        target_value: 3,
        time_frame: { unit: 'all_time' },
        filters: '',
        aircraft_types: 'C172, PA34',
      };
      const result = evaluateCurrency(flights, rule, aircrafts);
      expect(result.current).toBe(240);
      expect(result.meetsRequirement).toBe(true);
    });

    it('combines filters (categories) and aircraft_types with AND', () => {
      const rule = {
        metric: 'time.total_time',
        comparison: '>=',
        target_value: 1,
        time_frame: { unit: 'all_time' },
        filters: 'SEP',
        aircraft_types: 'PA28, PA34',
      };
      const result = evaluateCurrency(flights, rule, aircrafts);
      expect(result.current).toBe(120);
      expect(result.meetsRequirement).toBe(true);
    });

    it('returns 0 when no flights match aircraft_types', () => {
      const rule = {
        metric: 'time.total_time',
        comparison: '>=',
        target_value: 1,
        time_frame: { unit: 'all_time' },
        filters: '',
        aircraft_types: 'B738',
      };
      const result = evaluateCurrency(flights, rule, aircrafts);
      expect(result.current).toBe(0);
      expect(result.meetsRequirement).toBe(false);
    });
  });

  describe('zero landing targets', () => {
    const flights = [{ date: '2026-01-01', landings: { day: 0, night: 0 }, time: { total_time: 60 } }];
    const time_frame = { unit: 'days', value: 90 };

    it.each([0, '0'])('has no expiry without landings, target %j', (target_value) => {
      const rule = { metric: 'landings.all', comparison: '<=', target_value, time_frame };
      expect(getCurrencyExpiryForRule(flights, rule, [])).toBeNull();
    });

    it('has no expiry for a landing sub-metric without landings', () => {
      const rule = {
        metric: 'time.total_time', comparison: '<=', target_value: 10, time_frame,
        sub_metrics: [{ metric: 'landings.all', comparison: '>=', target_value: '0' }],
      };
      expect(getCurrencyExpiryForRule(flights, rule, [])).toBeNull();
    });

    it('evaluates a landing sub-metric target stored as text', () => {
      const rule = {
        metric: 'time.total_time', comparison: '>=', target_value: 1, time_frame,
        sub_metrics: [{ metric: 'landings.all', comparison: '>=', target_value: '0' }],
      };
      expect(evaluateCurrency([], rule, []).subResults[0].percent).toBe(0);
    });
  });
});
