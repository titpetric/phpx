//go:build phpx

package phpx

import "testing"

func TestExtensionLoaded(t *testing.T) {
	exists := func(name string) bool { return name == "mb_strlen" || name == "utf8_encode" || name == "bcadd" }
	hasClass := func(name string) bool { return name == "DOMDocument" || name == "PDO" }
	if !extensionLoaded(exists, hasClass, "MBString") || !extensionLoaded(exists, hasClass, "spl") {
		t.Fatal("mbstring and spl should be loaded")
	}
	if !extensionLoaded(exists, hasClass, "xml") {
		t.Fatal("xml names utf8_encode, which this runtime carries for phpunit's gate")
	}
	if !extensionLoaded(exists, hasClass, "dom") {
		t.Fatal("dom names a class marker and the class is present")
	}
	if !extensionLoaded(exists, hasClass, "pdo") {
		t.Fatal("pdo names a class marker and the class is present")
	}
	for _, driver := range []string{"pdo_mysql", "pdo_pgsql", "pdo_sqlite"} {
		if !extensionLoaded(exists, hasClass, driver) {
			t.Fatalf("%s names the PDO driver the binding carries", driver)
		}
	}
	if !extensionLoaded(exists, hasClass, "bcmath") {
		t.Fatal("bcmath names bcadd, which the runtime carries")
	}
	if extensionLoaded(exists, hasClass, "xmlwriter") {
		t.Fatal("xmlwriter names XMLWriter, which this runtime does not carry")
	}
	if extensionLoaded(exists, hasClass, "libxml") {
		t.Fatal("libxml stays off the table, its stub function is not a surface")
	}
	if extensionLoaded(exists, hasClass, "ctype") || extensionLoaded(exists, hasClass, "imagick") {
		t.Fatal("ctype has no marker function here and imagick is unknown")
	}
}
