-- A category name is unique regardless of the case: "Torte" and "torte" are the same name.
CREATE UNIQUE INDEX category_name_unique ON catalogue.category (lower(name));