package legacyschema

import (
	"fmt"
	"gorm.io/gorm"
	"regexp"
	"strings"
)

func catalog(db *gorm.DB) (map[string]string, string, error) {
	objects := map[string]string{}
	namespace := "main"
	var rows []struct{ Name, Kind string }
	if db.Dialector.Name() == "postgres" {
		if err := db.Raw("SELECT current_schema()").Scan(&namespace).Error; err != nil {
			return nil, "", err
		}
		if namespace == "" {
			return nil, "", fmt.Errorf("current schema is not available")
		}
		if err := db.Raw(`SELECT c.relname AS name,CASE WHEN c.relkind='r' THEN 'table' ELSE c.relkind::text END AS kind FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relkind IN ('r','p','v','m','f')`).Scan(&rows).Error; err != nil {
			return nil, "", err
		}
	} else {
		if err := db.Raw("SELECT name,type AS kind FROM main.sqlite_schema WHERE type IN ('table','view') AND name NOT LIKE 'sqlite_%'").Scan(&rows).Error; err != nil {
			return nil, "", err
		}
	}
	for _, row := range rows {
		objects[row.Name] = row.Kind
	}
	return objects, namespace, nil
}
func readTable(db *gorm.DB, t *Table) error {
	if db.Dialector.Name() == "postgres" {
		return readPostgres(db, t)
	}
	var rows []struct {
		Name, Type string
		Required   int
		DfltValue  *string
		PK, Hidden int
	}
	if err := db.Raw(`SELECT name,type,"notnull" AS required,dflt_value,pk,hidden FROM pragma_table_xinfo(?) ORDER BY cid`, t.Name).Scan(&rows).Error; err != nil {
		return err
	}
	if err := db.Raw("SELECT sql FROM main.sqlite_schema WHERE name=? AND type IN ('table','view')", t.Name).Scan(&t.Definition).Error; err != nil {
		return err
	}
	for _, r := range rows {
		def := ""
		if r.DfltValue != nil {
			def = *r.DfltValue
		}
		t.Columns = append(t.Columns, Column{Name: r.Name, Type: normalType(r.Type), Nullable: r.Required == 0, Default: def, PrimaryKey: r.PK > 0, Auto: r.PK > 0 && sqliteAuto(t.Definition), Hidden: r.Hidden != 0})
	}
	var indexes []struct {
		Name    string
		Unique  int
		Origin  string
		Partial int
	}
	if err := db.Raw(`SELECT name,"unique",origin,partial FROM pragma_index_list(?) ORDER BY name`, t.Name).Scan(&indexes).Error; err != nil {
		return err
	}
	for _, idx := range indexes {
		var definition string
		if err := db.Raw("SELECT COALESCE(sql,'') FROM main.sqlite_schema WHERE name=? AND type='index'", idx.Name).Scan(&definition).Error; err != nil {
			return err
		}
		if definition == "" {
			var cols []struct{ Name string }
			if err := db.Raw("SELECT name FROM pragma_index_info(?) ORDER BY seqno", idx.Name).Scan(&cols).Error; err != nil {
				return err
			}
			var names []string
			for _, c := range cols {
				names = append(names, c.Name)
			}
			definition = "(" + strings.Join(names, ",") + ")"
		}
		t.Indexes = append(t.Indexes, Index{Name: idx.Name, Unique: idx.Unique != 0, Definition: definition})
	}
	return nil
}
func readPostgres(db *gorm.DB, t *Table) error {
	var rows []struct {
		Name, Type, DefaultValue   string
		Nullable, PrimaryKey, Auto bool
		Generated                  string
	}
	if err := db.Raw(`SELECT a.attname AS name,pg_catalog.format_type(a.atttypid,a.atttypmod) AS type,NOT a.attnotnull AS nullable,COALESCE(pg_catalog.pg_get_expr(d.adbin,d.adrelid),'') AS default_value,EXISTS(SELECT 1 FROM pg_catalog.pg_index i WHERE i.indrelid=c.oid AND i.indisprimary AND a.attnum=ANY(i.indkey)) AS primary_key,(a.attidentity<>'' OR EXISTS(SELECT 1 FROM pg_catalog.pg_depend dep WHERE dep.classid='pg_attrdef'::regclass AND dep.objid=d.oid AND dep.refclassid='pg_class'::regclass AND dep.refobjid=pg_catalog.pg_get_serial_sequence(quote_ident(n.nspname)||'.'||quote_ident(c.relname),a.attname)::regclass)) AS auto,a.attgenerated::text AS generated FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid=c.oid AND d.adnum=a.attnum WHERE n.nspname=current_schema() AND c.relname=? AND a.attnum>0 AND NOT a.attisdropped ORDER BY a.attnum`, t.Name).Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		t.Columns = append(t.Columns, Column{Name: r.Name, Type: normalType(r.Type), Nullable: r.Nullable, Default: r.DefaultValue, PrimaryKey: r.PrimaryKey, Auto: r.Auto, Hidden: r.Generated != ""})
	}
	var indexes []struct {
		Name, Definition string
		Unique, Invalid  bool
	}
	if err := db.Raw(`SELECT ci.relname AS name,pg_catalog.pg_get_indexdef(i.indexrelid) AS definition,i.indisunique AS unique,NOT i.indisvalid AS invalid FROM pg_catalog.pg_index i JOIN pg_catalog.pg_class c ON c.oid=i.indrelid JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace JOIN pg_catalog.pg_class ci ON ci.oid=i.indexrelid WHERE n.nspname=current_schema() AND c.relname=? AND NOT i.indisprimary ORDER BY ci.relname`, t.Name).Scan(&indexes).Error; err != nil {
		return err
	}
	for _, r := range indexes {
		t.Indexes = append(t.Indexes, Index{Name: r.Name, Unique: r.Unique, Definition: r.Definition, Invalid: r.Invalid})
	}
	var constraints []string
	if err := db.Raw(`SELECT con.conname||':'||pg_catalog.pg_get_constraintdef(con.oid) FROM pg_catalog.pg_constraint con JOIN pg_catalog.pg_class c ON c.oid=con.conrelid JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=? ORDER BY con.conname`, t.Name).Scan(&constraints).Error; err != nil {
		return err
	}
	t.Constraints = constraints
	return nil
}

var quotedSQLite = regexp.MustCompile("(?s)'(?:''|[^'])*'|\"(?:\"\"|[^\"])*\"|`(?:``|[^`])*`|\\[[^]]*\\]|/\\*.*?\\*/|--[^\\r\\n]*")
var autoKeyword = regexp.MustCompile(`(?i)\bAUTOINCREMENT\b`)

func sqliteAuto(definition string) bool {
	return autoKeyword.MatchString(quotedSQLite.ReplaceAllString(definition, ""))
}
