package sqlutil

import (
	"strings"
	"testing"
)

func TestSplitDefaultDelimiter(t *testing.T) {
	script := `
-- comentario con ; dentro
CREATE TABLE uno (id INT, texto VARCHAR(20) DEFAULT 'a;b');
INSERT INTO uno VALUES (1, 'hola; mundo'); # otro ;
`
	stmts, err := SplitScript(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(stmts) != 2 {
		t.Fatalf("se esperaban 2 sentencias, se obtuvieron %d: %#v", len(stmts), stmts)
	}
	if !strings.HasPrefix(stmts[0], "-- comentario") {
		t.Errorf("la primera sentencia debe conservar el comentario: %q", stmts[0])
	}
	if !strings.Contains(stmts[1], "hola; mundo") {
		t.Errorf("el punto y coma dentro de cadena se perdió: %q", stmts[1])
	}
}

func TestSplitDelimiterDollar(t *testing.T) {
	script := `
DELIMITER $$
CREATE PROCEDURE p()
BEGIN
  SELECT 1;
  SELECT 'a$$b';
END$$
DELIMITER ;
SELECT 2;
`
	stmts, err := SplitScript(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(stmts) != 2 {
		t.Fatalf("se esperaban 2 sentencias, se obtuvieron %d: %#v", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "CREATE PROCEDURE") || strings.Contains(stmts[0], "DELIMITER") {
		t.Errorf("procedimiento mal delimitado: %q", stmts[0])
	}
	if !strings.Contains(stmts[1], "SELECT 2") {
		t.Errorf("sentencia final inesperada: %q", stmts[1])
	}
}

func TestSplitUnterminated(t *testing.T) {
	if _, err := SplitScript("SELECT 'sin cerrar;"); err == nil {
		t.Fatal("se esperaba error por cadena sin cerrar")
	}
}
