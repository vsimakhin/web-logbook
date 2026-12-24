import { describe, it, expect } from 'vitest';
import { clearInapplicablePdfCategory, isPdfCategoryApplicable } from './helpers';

// "Landings" is renamed to "LDG" in the settings
const defaultCategories = ['Custom', 'Departure', 'Arrival', 'LDG', 'Remarks'];

const cases = [
  { name: 'user-defined category', category: 'Water Operations', applicable: true },
  { name: 'standard category', category: 'Departure', applicable: false },
  { name: 'renamed standard category', category: 'LDG', applicable: false },
  { name: 'original name of a renamed standard category', category: 'Landings', applicable: true },
  { name: '"Custom"', category: 'Custom', applicable: false },
  { name: 'empty category', category: '', applicable: true },
  { name: 'missing category', category: undefined, applicable: true },
];

describe('Custom fields helpers', () => {
  describe('isPdfCategoryApplicable', () => {
    it.each(cases)('returns $applicable for $name', ({ category, applicable }) => {
      expect(isPdfCategoryApplicable(category, defaultCategories)).toBe(applicable);
    });

    it('keeps an empty category applicable while the standard names are not loaded yet', () => {
      // useSettings returns "" for every field name until the settings are loaded
      expect(isPdfCategoryApplicable('', ['Custom', '', ''])).toBe(true);
    });
  });

  describe('clearInapplicablePdfCategory', () => {
    it.each(cases)('handles $name', ({ category, applicable }) => {
      const field = { uuid: '1', name: 'Water landings', category, pdf_category: 'WATER OPS' };

      expect(clearInapplicablePdfCategory(field, defaultCategories)).toEqual({
        ...field,
        pdf_category: applicable ? 'WATER OPS' : '',
      });
    });

    it('does not change the original field, so the typed text can be restored', () => {
      const field = { uuid: 'new', category: 'LDG', pdf_category: 'WATER OPS' };

      const cleared = clearInapplicablePdfCategory(field, defaultCategories);
      expect(cleared.pdf_category).toBe('');
      expect(field.pdf_category).toBe('WATER OPS');

      const switchedBack = { ...field, category: 'Water Operations' };
      expect(clearInapplicablePdfCategory(switchedBack, defaultCategories).pdf_category).toBe('WATER OPS');
    });
  });
});
