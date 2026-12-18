name: A property declares php 8.2's DNF type
description: >
  php 8.2 reads a disjunctive normal form type, an intersection inside a union,
  in a property declaration, a parameter and a return type. symfony/config's
  `NodeBuilder` declares `protected (NodeDefinition&ParentNodeDefinitionInterface)|null
  $parent = null;`, and the fork's class body took no member that opens with a
  parenthesis, so the file failed to parse. The spelling reaches reflection as
  php writes it. php defines the expected output.
---
<?php

interface Label
{
	public function label(): string;
}

class Node implements Label
{
	public function label(): string
	{
		return 'node';
	}
}

class Builder
{
	protected (Node&Label)|null $parent = null;

	public function setParent((Node&Label)|null $node): static
	{
		$this->parent = $node;
		return $this;
	}

	public function getParent(): (Node&Label)|null
	{
		return $this->parent;
	}
}

$b = new Builder;
var_dump($b->getParent());
$b->setParent(new Node);
var_dump($b->getParent() instanceof Label, $b->getParent()->label());

$p = new ReflectionProperty(Builder::class, 'parent');
echo $p->getType(), "\n";
echo (string) $p->getType(), "\n";
?>
---
NULL
bool(true)
string(4) "node"
(Node&Label)|null
(Node&Label)|null
