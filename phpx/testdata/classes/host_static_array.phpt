name: "A host static's array answered through parent:: keeps its shape"
description: >
  A class that extends DateTime and calls `parent::getLastErrors()` answers
  php's warning and error table, an array. The fork wrapped anything a host
  static returned as a pointer to a struct into an object of the class that
  made the call, so Carbon's `parent::getLastErrors()` inside
  `rawCreateFromFormat()` answered a Carbon instance and a strict-mode parse
  raised "Cannot use object of type Carbon\Carbon as array". A value the
  interpreter already holds passes through as it came. php defines the
  expected output.
---
<?php

class Stamp extends DateTime
{
	public static function parentErrors()
	{
		return parent::getLastErrors();
	}
}

DateTime::createFromFormat('Y-m-d', 'not-a-date');
$errors = Stamp::parentErrors();
echo 'array: ', is_array($errors) ? 'yes' : 'no', "\n";
echo 'errors: ', $errors['error_count'] > 0 ? 'yes' : 'no', "\n";
echo 'first: ', $errors['errors'][0], "\n";
?>
---
array: yes
errors: yes
first: A four digit year could not be found
