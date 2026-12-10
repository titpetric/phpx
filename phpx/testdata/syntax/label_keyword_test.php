<?php
goto self;
echo "skipped\n";
self:
echo "self\n";
goto parent;
echo "skipped\n";
parent:
echo "parent\n";
