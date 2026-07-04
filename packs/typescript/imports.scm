(import_statement source: (string) @import.static)
(call_expression
  function: (identifier) @_fn (#eq? @_fn "require")
  arguments: (arguments (string) @import.static))
(call_expression
  function: (import)
  arguments: (arguments (string) @import.dynamic))
(call_expression
  function: (import)
  arguments: (arguments [(template_string) (identifier)] @import.dynamic.computed))
