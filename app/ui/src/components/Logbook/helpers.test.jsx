import { describe, it, expect } from 'vitest';
import {
  dateWithDepartureTimeComparator, createDateColumn, createCustomFieldColumns, getAdditionalCategories,
  getCustomFieldColumnsForGrouping, removeDuplicateColumns, removeDuplicateGroupFields, resolveVisibleColumns
} from './helpers';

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

  describe('custom field category', () => {
    it.each([
      { name: 'exact category', fieldCategory: 'Water', category: 'Water', matches: true },
      { name: 'other category', fieldCategory: 'Water', category: 'Custom', matches: false },
      { name: 'empty category is "Custom"', fieldCategory: '', category: 'Custom', matches: true },
      { name: 'blank category is "Custom"', fieldCategory: '  ', category: 'Custom', matches: true },
      { name: 'missing category is "Custom"', fieldCategory: undefined, category: 'Custom', matches: true },
      { name: 'null category is "Custom"', fieldCategory: null, category: 'Custom', matches: true },
      { name: 'spaces around the field category', fieldCategory: ' Water ', category: 'Water', matches: true },
      { name: 'spaces around "Custom"', fieldCategory: ' Custom ', category: 'Custom', matches: true },
      { name: 'spaces around the header', fieldCategory: 'Departure', category: ' Departure ', matches: true },
      { name: 'empty category does not match a blank header', fieldCategory: '', category: ' ', matches: false },
    ])('$name', ({ fieldCategory, category, matches }) => {
      const customFields = [{ uuid: '1', name: 'Field', type: 'text', category: fieldCategory }];
      const want = matches ? ['custom_fields.1'] : [];

      expect(createCustomFieldColumns({ customFields, category }).map(column => column.field)).toEqual(want);
      expect(getCustomFieldColumnsForGrouping(customFields, category).map(column => column.field)).toEqual(want);
    });

    it('does not treat a standard category with surrounding spaces as an additional one', () => {
      expect(getAdditionalCategories({
        defaultCategories: ['Custom', ' Departure '],
        userDefinedCategories: ['Departure', 'Water'],
      })).toEqual(['Water']);
    });
  });

  describe('duplicate fields', () => {
    it('keeps the first column of a field', () => {
      const columns = [{ field: 'a', id: 1 }, { field: 'b', id: 2 }, { field: 'a', id: 3 }];
      expect(removeDuplicateColumns(columns).map(column => column.id)).toEqual([1, 2]);
    });

    it('keeps a field in its first group only and drops empty groups', () => {
      const groups = [
        { groupId: 'A', children: [{ field: 'a' }, { field: 'x' }] },
        { groupId: 'B', children: [{ field: 'b' }, { field: 'x' }] },
        { groupId: 'C', children: [{ field: 'x' }] },
      ];
      expect(removeDuplicateGroupFields(groups)).toEqual([
        { groupId: 'A', children: [{ field: 'a' }, { field: 'x' }] },
        { groupId: 'B', children: [{ field: 'b' }] },
      ]);
    });
  });

  describe('resolveVisibleColumns', () => {
    const columns = ['date', 'custom_fields.new', 'remarks', 'tags'].map(field => ({ field }));

    it.each([
      {
        name: 'keeps the default order without a saved layout',
        saved: [], hidden: [],
        want: ['date', 'custom_fields.new', 'remarks', 'tags'],
      },
      {
        name: 'uses the saved order',
        saved: ['tags', 'remarks', 'custom_fields.new', 'date'], hidden: [],
        want: ['tags', 'remarks', 'custom_fields.new', 'date'],
      },
      {
        name: 'keeps removed columns hidden',
        saved: ['remarks', 'date', 'custom_fields.new'], hidden: ['tags'],
        want: ['remarks', 'date', 'custom_fields.new'],
      },
      {
        name: 'adds a new custom field after the saved columns',
        saved: ['remarks', 'date'], hidden: ['tags'],
        want: ['remarks', 'date', 'custom_fields.new'],
      },
      {
        name: 'adds several unsaved columns in their default order',
        saved: ['remarks'], hidden: [],
        want: ['remarks', 'date', 'custom_fields.new', 'tags'],
      },
      {
        name: 'ignores saved and hidden fields that no longer exist',
        saved: ['remarks', 'custom_fields.deleted', 'date', 'custom_fields.new'], hidden: ['tags', 'custom_fields.gone'],
        want: ['remarks', 'date', 'custom_fields.new'],
      },
      {
        name: 'returns nothing when every column was removed',
        saved: [], hidden: ['date', 'custom_fields.new', 'remarks', 'tags'],
        want: [],
      },
    ])('$name', ({ saved, hidden, want }) => {
      expect(resolveVisibleColumns(columns, saved, hidden).map(column => column.field)).toEqual(want);
    });

    it('returns the original column definitions', () => {
      expect(resolveVisibleColumns(columns, ['tags'], [])[0]).toBe(columns[3]);
    });
  });
});
