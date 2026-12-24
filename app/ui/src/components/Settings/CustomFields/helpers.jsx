/**
 * Checks if a custom field in the given category can have its own PDF category.
 * Standard categories are always exported under their own PDF header.
 * @param {string} category - Category of the custom field
 * @param {string[]} defaultCategories - Standard categories, as returned by useCustomFields
 * @returns {boolean} - True if the PDF category applies
 */
export const isPdfCategoryApplicable = (category, defaultCategories) =>
  !category || !defaultCategories.includes(category);

/**
 * Returns the custom field with an empty PDF category if it does not apply to the field's category
 * @param {object} field - Custom field
 * @param {string[]} defaultCategories - Standard categories, as returned by useCustomFields
 * @returns {object} - The same field, or a copy with the PDF category cleared
 */
export const clearInapplicablePdfCategory = (field, defaultCategories) =>
  isPdfCategoryApplicable(field.category, defaultCategories) ? field : { ...field, pdf_category: "" };
