(export_statement
  declaration: (function_declaration name: (identifier) @export.name))
(export_statement
  declaration: (class_declaration name: (identifier) @export.name))
(export_statement
  declaration: (lexical_declaration (variable_declarator name: (identifier) @export.name)))
(export_statement
  (export_clause (export_specifier name: (identifier) @export.name)))
