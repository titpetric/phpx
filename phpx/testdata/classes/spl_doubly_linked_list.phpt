name: SplDoublyLinkedList iterator modes
runner:
  flatstack: false
description: >
  The doubly linked list iterates forward by default and backward once
  setIteratorMode() names IT_MODE_LIFO, and iterating with IT_MODE_KEEP leaves
  the elements in place. SplStack starts LIFO and SplQueue FIFO, and
  getIteratorMode() prints the mode each holds. hoa/iterator's Buffer drives
  the list this way, so akaunting's report filters needed the modes to run.
  Flatstack opts out: its foreach walks an object's properties where the
  interpreter calls the Iterator methods. The expected output is what php
  prints for this source.
---
<?php
var_dump(SplDoublyLinkedList::IT_MODE_LIFO, SplDoublyLinkedList::IT_MODE_FIFO, SplDoublyLinkedList::IT_MODE_DELETE, SplDoublyLinkedList::IT_MODE_KEEP);

$l = new SplDoublyLinkedList();
$l->push('a');
$l->push('b');
$l->push('c');
echo $l->getIteratorMode(), "\n";
$l->setIteratorMode(SplDoublyLinkedList::IT_MODE_LIFO | SplDoublyLinkedList::IT_MODE_KEEP);
echo $l->getIteratorMode(), "\n";
$parts = [];
foreach ($l as $k => $v) {
    $parts[] = $k . ':' . $v;
}
echo implode(' ', $parts), "\n", count($l), "\n";

$l->setIteratorMode(SplDoublyLinkedList::IT_MODE_FIFO | SplDoublyLinkedList::IT_MODE_KEEP);
$parts = [];
foreach ($l as $k => $v) {
    $parts[] = $k . ':' . $v;
}
echo implode(' ', $parts), "\n";

$l->rewind();
$l->next();
$l->prev();
echo $l->key(), ':', $l->current(), "\n";

$s = new SplStack();
$s->push(1);
$s->push(2);
echo $s->getIteratorMode(), "\n";
$parts = [];
foreach ($s as $v) {
    $parts[] = (string) $v;
}
echo implode(' ', $parts), "\n";
echo $s->pop(), $s->top(), "\n";

$q = new SplQueue();
$q->enqueue(1);
$q->enqueue(2);
echo $q->getIteratorMode(), "\n";
echo $q->dequeue(), $q->dequeue(), "\n";
echo count($q), "\n";
?>
---
int(2)
int(0)
int(1)
int(0)
0
2
2:c 1:b 0:a
3
0:a 1:b 2:c
0:a
6
2 1
21
4
12
0
