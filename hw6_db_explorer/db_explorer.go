package main

import (
	"database/sql"
	"db_explorer/middleware"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// тут вы пишете код
// обращаю ваше внимание - в этом задании запрещены глобальные переменные

type DbExplorer struct {
	db         *sql.DB
	TableNames []string
	Tables     map[string]Table
}

type Table struct {
	Name       string
	Columns    []Column
	PrimaryKey *Column
}

type Response struct {
	Error    string         `json:"error,omitempty"`
	Response map[string]any `json:"response,omitempty"`
}

type Column struct {
	Name          string
	Type          string
	GoType        reflect.Type
	ScanType      reflect.Type
	Nullable      bool
	Default       any
	Key           string
	Extra         string
	AutoIncrement bool
}

func (c *Column) SetType() {
	switch {
	case strings.Contains(c.Type, "int"):
		c.GoType = reflect.TypeFor[int64]()
		if c.Nullable {
			c.ScanType = reflect.TypeFor[sql.NullInt64]() //reflect.TypeOf(sql.NullInt64{})
		} else {
			c.ScanType = c.GoType
		}
	case strings.Contains(c.Type, "char") || strings.Contains(c.Type, "text"):
		c.GoType = reflect.TypeFor[string]()
		if c.Nullable {
			c.ScanType = reflect.TypeFor[sql.NullString]()
		} else {
			c.ScanType = c.GoType
		}
	case c.Type == "float" || c.Type == "double":
		c.GoType = reflect.TypeFor[float64]()
		if c.Nullable {
			c.ScanType = reflect.TypeFor[sql.NullFloat64]()
		} else {
			c.ScanType = c.GoType
		}
	case strings.Contains(c.Type, "date"):
		c.GoType = reflect.TypeFor[time.Time]()
		if c.Nullable {
			c.ScanType = reflect.TypeFor[sql.NullTime]()
		} else {
			c.ScanType = c.GoType
		}
	default:
		c.GoType = reflect.TypeFor[string]()
		if c.Nullable {
			c.ScanType = reflect.TypeFor[sql.NullString]()
		} else {
			c.ScanType = c.GoType
		}
	}
}

func (c *Column) ParseValue(value string) (realValue any, err error) {
	switch c.GoType.Kind() {
	case reflect.String:
		realValue = value
	case reflect.Int64:
		realValue, err = strconv.ParseInt(value, 10, 64)
	case reflect.Float64:
		realValue, err = strconv.ParseFloat(value, 64)
	default:
		realValue = value
	}
	return realValue, err
}

func (c *Column) PrepareResultVariable() any {
	if c.Nullable {
		return reflect.New(c.ScanType).Interface()
	} else {
		return reflect.New(c.GoType).Interface()
	}
}

func (c Column) GetRealValue(value any) any {
	var realValue any
	switch v := value.(type) {
	case *string:
		realValue = *v
	case *int32:
		realValue = *v
	case *int64:
		realValue = *v
	case *float64:
		realValue = *v
	case *time.Time:
		realValue = *v
	case *sql.NullString:
		if v.Valid {
			realValue = v.String
		} else {
			realValue = nil
		}
	case *sql.NullInt64:
		if v.Valid {
			realValue = v.Int64
		} else {
			realValue = nil
		}
	case *sql.NullFloat64:
		if v.Valid {
			realValue = v.Float64
		} else {
			realValue = nil
		}
	case *sql.NullTime:
		if v.Valid {
			realValue = v.Time
		} else {
			realValue = nil
		}
	default:
		realValue = value
	}
	return realValue
}

func (d *DbExplorer) ListTables(w http.ResponseWriter, r *http.Request) {
	var result []string
	for _, table := range d.TableNames {
		result = append(result, d.Tables[table].Name)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Response{
		Response: map[string]any{"tables": result},
	})
}

func (d *DbExplorer) ListTablesHTML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width"/>
<title>Tables</title>
</head>
<body>
`))
	w.Write([]byte(`<H1>Tables</H1>`))
	for _, table := range d.TableNames {
		w.Write([]byte(`<h2><a href="/html/` + d.Tables[table].Name + `">` + d.Tables[table].Name + `</a></h2>`))

		tableHeader := `<table border=1>
		<tr>
		  <th>Name</th>
		  <th>Type</th>
		  <th>Nullable</th>
		  <th>Key</th>
		  <th>Has Default</th>
		  <th>Default Value</th>
		  <th>Extra</th>
		</tr>
		`
		w.Write([]byte(tableHeader))
		for _, column := range d.Tables[table].Columns {
			w.Write([]byte(`
			<tr>
			  <td>` + column.Name + `</td>
			  <td>` + column.Type + `</td>
			  <td>` + fmt.Sprint(column.Nullable) + `</td>
			  <td>` + fmt.Sprint(column.Key) + `</td>
			  <td>` + fmt.Sprint(column.Default != nil) + `</td>
			  <td>` + fmt.Sprint(column.Default) + `</td>
			  <td>` + column.Extra + `</td>
			</tr>
			`))
		}
		w.Write([]byte(`
</table>
</body>
</html>`))
	}
}

func (d *DbExplorer) GetTable(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		limitValue := r.Form.Get("limit")
		limit := 5
		if limitValue != "" {
			limit, err = strconv.Atoi(limitValue)
			if err != nil {
				log.Println("Invalid limit value:", limitValue)
			}
		}
		offsetValue := r.Form.Get("offset")
		offset := 0
		if offsetValue != "" {
			offset, err = strconv.Atoi(offsetValue)
			if err != nil {
				log.Println("Invalid offset value:", offsetValue)
			}
		}

		var columnsList strings.Builder
		for i, column := range table.Columns {
			columnsList.WriteByte('`')
			columnsList.WriteString(column.Name)
			columnsList.WriteByte('`')
			if i < len(table.Columns)-1 {
				columnsList.WriteString(", ")
			}
		}
		query := fmt.Sprintf("SELECT %s FROM %s", columnsList.String(), table.Name)
		var params []any
		if limit > 0 {
			query += " LIMIT ?"
			params = append(params, limit)
			if offset > 0 {
				query += " OFFSET ?"
				params = append(params, offset)
			}
		}
		log.Println(query, params)
		rows, err := d.db.Query(query, params...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var results []map[string]any
		for rows.Next() {
			/*values := make([]any, len(table.Columns))
			for i, c := range table.Columns {
				values[i] = c.PrepareResultVariable()
			}*/

			// alternative approach, since rows (unlike row) has ColumnTypes()
			columns, _ := rows.ColumnTypes()
			values := make([]any, len(columns))
			for i, column := range columns {
				//fmt.Println(column.Name(), column.DatabaseTypeName(), column.ScanType().String(), column.ScanType().Kind())
				values[i] = reflect.New(column.ScanType()).Interface()
			}

			err = rows.Scan(values...)
			if err != nil {
				log.Println(err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			result := make(map[string]any)
			for i, value := range values {
				realValue := table.Columns[i].GetRealValue(value)
				result[table.Columns[i].Name] = realValue
			}
			results = append(results, result)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Response{
			Response: map[string]any{"records": results},
		})
	})
}

func (d *DbExplorer) GetTableHTML(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		w.Header().Set("Content-Type", "text/html")

		w.Write([]byte(`
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width"/>
<title>` + tableName + `</title>
</head>
<body>
`))
		w.Write([]byte(`<h1><a href="/html/` + table.Name + `">` + table.Name + `</a></h1>`))

		tableHeader := `<table border=1>
		<tr>
		  <th>Name</th>
		  <th>Type</th>
		  <th>Nullable</th>
		  <th>Key</th>
		  <th>Has Default</th>
		  <th>Default Value</th>
		  <th>Extra</th>
		</tr>
		`
		w.Write([]byte(tableHeader))
		for _, column := range table.Columns {
			w.Write([]byte(`
			<tr>
			  <td>` + column.Name + `</td>
			  <td>` + column.Type + `</td>
			  <td>` + fmt.Sprint(column.Nullable) + `</td>
			  <td>` + fmt.Sprint(column.Key) + `</td>
			  <td>` + fmt.Sprint(column.Default != nil) + `</td>
			  <td>` + fmt.Sprint(column.Default) + `</td>
			  <td>` + column.Extra + `</td>
			</tr>
			`))
		}
		w.Write([]byte("</table>"))

		var columnsList strings.Builder
		for i, column := range table.Columns {
			columnsList.WriteByte('`')
			columnsList.WriteString(column.Name)
			columnsList.WriteByte('`')
			if i < len(table.Columns)-1 {
				columnsList.WriteString(", ")
			}
		}

		rows, err := d.db.Query(fmt.Sprintf("SELECT %s FROM %s", columnsList.String(), table.Name))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var results []map[string]any
		for rows.Next() {
			/*values := make([]any, len(table.Columns))
			for i, c := range table.Columns {
				values[i] = c.PrepareResultVariable()
			}*/

			// alternative approach, since rows (unlike row) has ColumnTypes()
			columns, _ := rows.ColumnTypes()
			values := make([]any, len(columns))
			for i, column := range columns {
				//fmt.Println(column.Name(), column.DatabaseTypeName(), column.ScanType().String(), column.ScanType().Kind())
				values[i] = reflect.New(column.ScanType()).Interface()
			}

			err = rows.Scan(values...)
			if err != nil {
				log.Println(err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			result := make(map[string]any)
			for i, value := range values {
				realValue := table.Columns[i].GetRealValue(value)
				result[table.Columns[i].Name] = realValue
			}

			results = append(results, result)
		}

		w.Write([]byte(`<table border=1>
		<tr>`))
		for _, column := range table.Columns {
			w.Write([]byte(`
			<th>` + column.Name + `</th>`))
		}
		w.Write([]byte(`
		</tr>`))

		for _, result := range results {
			w.Write([]byte(`
			<tr>`))
			for _, column := range table.Columns {
				w.Write([]byte(`
				<td>` + fmt.Sprint(result[column.Name]) + `</td>`))
			}
			w.Write([]byte(`
			</tr>
			`))
		}
		w.Write([]byte(`
</table>
</body>
</html>`))
	})
}

func (d *DbExplorer) GetRow(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		if table.PrimaryKey == nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Response{
				Error: "primary key not found",
			})
			return
		}

		id := r.PathValue("id")
		parsedID, err := table.PrimaryKey.ParseValue(id)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Response{
				Error: "provided primary key type is incorrect",
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")

		var columnsList strings.Builder
		for i, column := range table.Columns {
			columnsList.WriteByte('`')
			columnsList.WriteString(column.Name)
			columnsList.WriteByte('`')
			if i < len(table.Columns)-1 {
				columnsList.WriteString(", ")
			}
		}
		log.Println(fmt.Sprintf("SELECT %s FROM %s where `%s`=?", columnsList.String(), table.Name, table.PrimaryKey.Name), parsedID)
		row := d.db.QueryRow(fmt.Sprintf("SELECT %s FROM %s where `%s`=?", columnsList.String(), table.Name, table.PrimaryKey.Name), parsedID)

		values := make([]any, len(table.Columns))
		for i, c := range table.Columns {
			values[i] = c.PrepareResultVariable()
		}

		err = row.Scan(values...)
		if err != nil {
			code := http.StatusInternalServerError
			msg := err.Error()
			if err == sql.ErrNoRows {
				code = http.StatusNotFound
				msg = "record not found"
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(Response{
				Error: msg,
			})
			return
		}

		result := make(map[string]any)

		for i, value := range values {
			realValue := table.Columns[i].GetRealValue(value)
			result[table.Columns[i].Name] = realValue
		}

		_ = json.NewEncoder(w).Encode(Response{
			Response: map[string]any{"record": result},
		})
	})
}

func (d *DbExplorer) AddRow(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		var postParams map[string]any
		err := json.Unmarshal(body, &postParams)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for k, v := range postParams {
			log.Printf("%s=%v and is %T\n", k, v, v)
		}

		columnsToIgnore := make(map[string]bool)
		// Ignore primary key if it has auto_increment
		if table.PrimaryKey != nil && table.PrimaryKey.AutoIncrement {
			columnsToIgnore[table.PrimaryKey.Name] = true
		}

		var columnsNames []string //strings.Builder
		var columnsValues []any
		var columnsValuesPlaceholders []string //strings.Builder
		for _, column := range table.Columns {
			value, ok := postParams[column.Name]
			if !ok {
				if column.Default != nil { // column has default value in table, so safe to skip it
					continue
				} else if column.Nullable { // column is nullable, so safe to skip it
					continue
				} else { // IRL we should fail here, but in tests we are expected to set empty value if user have not supplied value
					value = reflect.New(column.GoType).Interface()
				}
			}
			if value == nil {
				if !column.Nullable {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Response{
						Error: fmt.Sprintf("field %s have invalid type", column.Name),
					})
					return
				}
			} else {
				if column.GoType.Kind() == reflect.Int64 {
					if v, ok := value.(float64); ok { // all numbers in JSON are parsed as float64
						value = int64(v) // thus we must convert to int64 is needed
					}
				}
				// hack for empty value case
				valueType := reflect.TypeOf(value)
				if valueType.Kind() == reflect.Pointer {
					valueType = reflect.TypeOf(value).Elem()
				}
				if valueType != column.GoType {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Response{
						Error: fmt.Sprintf("field %s have invalid type", column.Name),
					})
					return
				}
			}

			if columnsToIgnore[column.Name] {
				continue
			}

			columnsNames = append(columnsNames, "`"+column.Name+"`")
			columnsValuesPlaceholders = append(columnsValuesPlaceholders, "?")
			columnsValues = append(columnsValues, value)
		}
		columnsNamesStr := strings.Join(columnsNames, ",")
		columnsValuesPlaceholdersStr := strings.Join(columnsValuesPlaceholders, ",")
		log.Println(fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table.Name, columnsNamesStr, columnsValuesPlaceholdersStr), columnsValues)
		result, err := d.db.Exec(fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table.Name, columnsNamesStr, columnsValuesPlaceholdersStr), columnsValues...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		lastID, err := result.LastInsertId()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Response{
			Response: map[string]any{table.PrimaryKey.Name: lastID},
		})
	})
}

func (d *DbExplorer) UpdateRow(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		if table.PrimaryKey == nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Response{
				Error: "primary key not found",
			})
			return
		}

		id := r.PathValue("id")
		parsedID, err := table.PrimaryKey.ParseValue(id)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Response{
				Error: "provided primary key type is incorrect",
			})
			return
		}
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		var postParams map[string]any
		err = json.Unmarshal(body, &postParams)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		for k, v := range postParams {
			log.Printf("%s=%v and is %T\n", k, v, v)
		}

		columnsToReject := make(map[string]bool)
		// primary key нельзя обновлять у существующей записи
		if table.PrimaryKey != nil {
			columnsToReject[table.PrimaryKey.Name] = true
		}

		var columnsNames []string
		var placeholdersValues []any
		//i := 0
		for _, column := range table.Columns {
			value, ok := postParams[column.Name]
			if !ok { // skip column is user have not supplied it
				continue
			}
			if value == nil {
				if !column.Nullable {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Response{
						Error: fmt.Sprintf("field %s have invalid type", column.Name),
					})
					return
				}
			} else {
				if column.GoType.Kind() == reflect.Int64 {
					if v, ok := value.(float64); ok { // all numbers in JSON are parsed as float64
						value = int64(v) // thus we must convert to int64 is needed
					}
				}
				if reflect.TypeOf(value) != column.GoType {
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(Response{
						Error: fmt.Sprintf("field %s have invalid type", column.Name),
					})
					return
				}
			}

			if columnsToReject[column.Name] {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(Response{
					Error: fmt.Sprintf("field %s have invalid type", column.Name),
				})
				return
			}

			columnsNames = append(columnsNames, "`"+column.Name+"`")
			placeholdersValues = append(placeholdersValues, value)
		}
		placeholdersValues = append(placeholdersValues, parsedID)
		var columnsNamesWithPlaceholders strings.Builder
		for i := range columnsNames {
			columnsNamesWithPlaceholders.WriteString(columnsNames[i])
			columnsNamesWithPlaceholders.WriteString(" = ?")
			if i < len(columnsNames)-1 {
				columnsNamesWithPlaceholders.WriteByte(',')
			}
		}
		log.Println(fmt.Sprintf("UPDATE %s SET %s WHERE `%s`=?", table.Name, columnsNamesWithPlaceholders.String(), table.PrimaryKey.Name), placeholdersValues)
		result, err := d.db.Exec(fmt.Sprintf("UPDATE %s SET %s WHERE `%s`=?", table.Name, columnsNamesWithPlaceholders.String(), table.PrimaryKey.Name), placeholdersValues...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Response{
			Response: map[string]any{"updated": affected},
		})
	})
}

func (d *DbExplorer) DeleteRow(tableName string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		table := d.Tables[tableName]

		if table.PrimaryKey == nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "primary key not found",
			})
			return
		}

		id := r.PathValue("id")
		parsedID, err := table.PrimaryKey.ParseValue(id)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(Response{
				Error: "provided primary key type is incorrect",
			})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		log.Println(fmt.Sprintf("DELETE FROM %s where `%s`=?", table.Name, table.PrimaryKey.Name), parsedID)
		result, err := d.db.Exec(fmt.Sprintf("DELETE FROM %s where `%s`=?", table.Name, table.PrimaryKey.Name), parsedID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_ = json.NewEncoder(w).Encode(Response{
			Response: map[string]any{"deleted": affected},
		})
	})
}

func NewDbExplorer(db *sql.DB) (http.Handler, error) {
	dbExplorer := DbExplorer{db: db, Tables: make(map[string]Table)}

	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		return nil, err
	}
	var table string
	for rows.Next() {
		err = rows.Scan(&table)
		if err != nil {
			return nil, err
		}
		dbExplorer.TableNames = append(dbExplorer.TableNames, table)
		dbExplorer.Tables[table] = Table{Name: table}
	}
	rows.Close()

	for _, table := range dbExplorer.Tables {
		rows, err := db.Query("SHOW COLUMNS FROM " + table.Name)
		if err != nil {
			return nil, err
		}

		for rows.Next() {
			var column Column
			var null string
			var defaultValue sql.NullString
			err = rows.Scan(&column.Name, &column.Type, &null, &column.Key, &defaultValue, &column.Extra)
			if err != nil {
				return nil, err
			}
			if null == "YES" {
				column.Nullable = true
			}
			if column.Key == "PRI" {
				if strings.Contains(column.Extra, "auto_increment") {
					column.AutoIncrement = true
				}
				table.PrimaryKey = &column
			}
			column.SetType()
			if defaultValue.Valid {
				column.Default, _ = column.ParseValue(defaultValue.String)
			}

			table.Columns = append(table.Columns, column)
		}
		dbExplorer.Tables[table.Name] = table
		rows.Close()
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", dbExplorer.ListTables)
	//mux.HandleFunc("/{$}", middleware.Method(dbExplorer.ListTables, "GET"))
	mux.HandleFunc("GET /", wrapperDefault)
	mux.HandleFunc("GET /html/", dbExplorer.ListTablesHTML)
	for _, table := range dbExplorer.Tables {
		mux.HandleFunc("GET /html/"+table.Name, dbExplorer.GetTableHTML(table.Name))
		mux.HandleFunc("GET /"+table.Name, dbExplorer.GetTable(table.Name))
		mux.HandleFunc("PUT /"+table.Name, dbExplorer.AddRow(table.Name))
		mux.HandleFunc("PUT /"+table.Name+"/", dbExplorer.AddRow(table.Name))
		mux.HandleFunc("GET /"+table.Name+"/{id}", dbExplorer.GetRow(table.Name))
		mux.HandleFunc("POST /"+table.Name+"/{id}", dbExplorer.UpdateRow(table.Name))
		mux.HandleFunc("DELETE /"+table.Name+"/{id}", dbExplorer.DeleteRow(table.Name))
	}

	// set global middleware
	siteHandler := middleware.AccessLog(mux)

	return siteHandler, nil
}

func wrapperDefault(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(Response{
		Error: "unknown table",
	})
}
