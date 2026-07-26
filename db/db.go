// db.go
package db

import (
	"database/sql"
	"epdcallinfo/config"
	"epdcallinfo/datastruct"
	"fmt"
	"log"
	"strings"
	"time"

	_ "time/tzdata"

	_ "github.com/denisenkom/go-mssqldb"
)

var (
	db *sql.DB
	// once sync.Once
)

// InitializeDB 初始化数据库连接池
func InitializeDB() {
	var err error
	// SQL Server 连接字符串
	config := config.GetConfig()
	connString := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s", config.DatabaseUser, config.DatabasePassword, config.DatabaseHost, config.DatabasePort, config.DatabaseName)

	// connString := "sqlserver://sa:Avaya123!@10.107.1.167:1433?database=dus"
	db, err = sql.Open("mssql", connString)
	if err != nil {
		log.Fatal("Error opening connection:", err.Error())
	}

	// 设置连接池参数
	db.SetMaxOpenConns(100)  // 最大打开连接数
	db.SetMaxIdleConns(20)   // 最大闲置连接数
	db.SetConnMaxLifetime(0) // 连接最大生命周期

}

// GetUsers 查询用户数据
func GetAdvCallInfo(params datastruct.AdvancedQueryParams) ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT * FROM epd_call_info_uat WHERE 1=1 "
	// args := []interface{}{}

	if params.Name != "" {
		query += " AND name like N'%" + params.Name + "%'"
	}

	if params.NameCN != "" {
		query += " AND name_cn like N'%" + params.NameCN + "%'"
	}

	if params.Email != "" {
		query += " AND email like '%" + params.Email + "%'"
	}

	if params.DateFrom != "" {
		dateTimeFrom := ""
		dateTimeFrom += params.DateFrom
		if params.TimeFrom == "" {
			dateTimeFrom += "00:00:00"
		} else {
			dateTimeFrom += params.TimeEnd
		}
		query += " AND call_date_time <= " + dateTimeFrom
	}

	if params.DateEnd != "" {
		dateTimeEnd := ""
		dateTimeEnd += params.DateEnd
		if params.TimeEnd == "" {
			dateTimeEnd += "23:59:59"
		} else {
			dateTimeEnd += params.TimeEnd
		}
		query += " AND call_date_time <= " + dateTimeEnd
	}

	if params.Agent != "" {
		query += " AND agent like '%" + params.Agent + "%'"
	}

	if params.DIR != "" {
		query += " AND dir like '%" + params.DIR + "%'"
	}

	if params.CallerID != "" {
		query += " AND caller_id like '%" + params.CallerID + "%'"
	}

	if params.CaseID != "" {
		query += " AND case_id like '%" + params.CaseID + "%'"
	}

	if params.Language != "" {
		query += " AND language line '%" + params.Language + "%'"
	}

	query += " ORDER BY call_date_time desc"
	log.Println("SQL statement : " + query)
	// 执行查询
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	// 存储结果
	var callInfo []map[string]interface{}
	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		callInfo = append(callInfo, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return callInfo, nil // Return the call info and row count
}

func GetCallInfo(params datastruct.QueryParams) ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT TOP (2000) "
	query += "case when case_id is not null AND case_id <> '' then LTRIM(RTRIM(case_id)) ELSE '' END +case when case_id_2nd is not null AND case_id_2nd <> '' then '<br>' + LTRIM(RTRIM(case_id_2nd)) ELSE '' END +case when case_id_3rd is not null AND case_id_3rd <> '' then '<br>' + LTRIM(RTRIM(case_id_3rd)) ELSE '' END +case when case_id_4th is not null AND case_id_4th <> '' then '<br>' + LTRIM(RTRIM(case_id_4th)) ELSE '' END AS case_id,"
	query += " call_id,call_date_time,dir,agent,caller_id,title,name_cn,tel_m,tel_n,tel_d,fax,email,acd_group,language,case_id_old,name,media,wrapup_code"
	query += " FROM epd_call_info_uat WHERE 1=1 "
	// args := []interface{}{}

	if params.Name != "" {
		query += " AND name like N'%" + params.Name + "%'"
	}
	if params.TelD != "" {
		query += " AND tel_d like '%" + params.TelD + "%'"
	}
	if params.Fax != "" {
		query += " AND fax like '%" + params.Fax + "%'"
	}
	if params.NameCN != "" {
		query += " AND name_cn like N'%" + params.NameCN + "%'"
	}
	if params.TelN != "" {
		query += " AND tel_n like '%" + params.TelN + "%'"
	}
	if params.TelM != "" {
		query += " AND (tel_m like '%" + params.TelM + "%' OR tel_n like '%" + params.TelM + "%' OR tel_d like '%" + params.TelM + "%' )"
	}
	if params.Email != "" {
		query += " AND email like '%" + params.Email + "%'"
	}
	if params.Title != "" && params.Title != "All" {
		query += " AND title like '%" + params.Title + "%'"
	}
	if params.Agent != "" {
		query += " AND agent like '%" + params.Agent + "%'"
	}
	if params.ACDGroup != "" {
		query += " AND acd_group like '%" + params.ACDGroup + "%'"
	}
	if params.Media != "" {
		query += " AND media like '%" + params.Media + "%'"
	}
	if params.CallerID != "" {
		query += " AND caller_id like '%" + params.CallerID + "%'"
	}
	if params.CaseID != "" {
		query += " AND (case_id like '%" + params.CaseID + "%' OR case_id_2nd like '%" + params.CaseID + "%' OR case_id_3rd like '%" + params.CaseID + "%' OR case_id_4th like '%" + params.CaseID + "%')"
	}
	if params.CallID != "" {
		query += " AND call_id like '%" + params.CallID + "%'"
	}
	if params.DateFrom != "" {

		utcTime, _ := time.Parse(time.RFC3339, params.DateFrom)

		loc, _ := time.LoadLocation("Asia/Shanghai") // Set your timezone
		localTime := utcTime.In(loc)

		formattedTime := localTime.Format("2006-01-02 15:04:00")

		query += " AND call_date_time >= '" + formattedTime + "'"
	}

	if params.DateTo != "" {

		utcTime, _ := time.Parse(time.RFC3339, params.DateTo)

		loc, _ := time.LoadLocation("Asia/Shanghai") // Set your timezone
		localTime := utcTime.In(loc)

		formattedTime := localTime.Format("2006-01-02 15:04:00")

		query += " AND call_date_time <= '" + formattedTime + "'"

	}

	query += " ORDER BY call_date_time desc"
	log.Println("SQL statement : " + query)
	// 执行查询
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	// 存储结果
	var callInfo []map[string]interface{}
	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		callInfo = append(callInfo, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return callInfo, nil // Return the call info and row count
}

func GetCallInfoByBlankWrapupCode() ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT TOP (2000) "
	query += "case when case_id is not null AND case_id <> '' then LTRIM(RTRIM(case_id)) ELSE '' END +case when case_id_2nd is not null AND case_id_2nd <> '' then '<br>' + LTRIM(RTRIM(case_id_2nd)) ELSE '' END +case when case_id_3rd is not null AND case_id_3rd <> '' then '<br>' + LTRIM(RTRIM(case_id_3rd)) ELSE '' END +case when case_id_4th is not null AND case_id_4th <> '' then '<br>' + LTRIM(RTRIM(case_id_4th)) ELSE '' END AS case_id,"
	query += " call_id,call_date_time,dir,agent,caller_id,title,name_cn,tel_m,tel_n,tel_d,fax,email,acd_group,language,case_id_old,name,media,wrapup_code"
	query += " FROM epd_call_info_uat WHERE 1=1 "
	// args := []interface{}{}

	query += " AND wrapup_code = ''"

	query += " ORDER BY call_date_time desc"
	log.Println("SQL statement : " + query)
	// 执行查询
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	// 存储结果
	var callInfo []map[string]interface{}
	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		callInfo = append(callInfo, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return callInfo, nil // Return the call info and row count
}

func GetWrapupCode() ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT * FROM epd_wrapup_code "
	log.Println("SQL statement : " + query)
	// 执行查询
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	// 存储结果
	var wrapupcodes []map[string]interface{}
	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		wrapupcodes = append(wrapupcodes, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return wrapupcodes, nil // Return the call info and row count
}

func GetAcdGroup() ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT * FROM epd_acd  WHERE 1=1"
	log.Println("SQL statement : " + query)

	// 存储结果
	var acdgroups []map[string]interface{}

	// 执行查询
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		acdgroups = append(acdgroups, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return acdgroups, nil // Return the call info and row count
}

func GetCallInfoByCaseID(caseID string) ([]map[string]interface{}, error) {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "SELECT * FROM epd_call_info_uat WHERE 1=1 "
	args := []interface{}{}

	// 存储结果
	var callInfo []map[string]interface{}

	if caseID != "" {
		query += " AND case_id = ?"
		args = append(args, caseID)
	} else {
		//如何case_id为空，则直接返回空结果
		return callInfo, nil
	}

	log.Println("SQL statement : " + query)
	// 执行查询
	rows, err := db.Query(query, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		log.Fatal(err)
	}

	rowCount := 0

	for rows.Next() {
		// 创建一个切片来存储每列的值
		values := make([]interface{}, len(columns))
		// 创建一个切片来存储指向每个值的指针
		for i := range values {
			values[i] = new(interface{})
		}

		// 扫描数据
		if err := rows.Scan(values...); err != nil {
			log.Fatal(err)
		}

		// 将扫描到的数据存储到 map 中
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = *(values[i].(*interface{}))
		}

		callInfo = append(callInfo, row)
		rowCount++ // 增加行计数

	}

	// Check for any error encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return callInfo, nil // Return the call info and row count
}

func UpdateCallInfoByCaseID(params datastruct.CallInfo) error {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "UPDATE epd_call_info_uat SET  wrapup_code = $1, title = $2, name = $3,  name_cn = $4,  tel_m = $5,  tel_d = $6, tel_n = $7, fax = $8, email = $9 WHERE call_id = $10  "

	log.Printf("Full SQL:\n%s\nParams:\n%q\n",
		strings.Replace(query, "$", "?", -1),
		[]interface{}{
			params.WrapupCode,
			params.Title,
			params.Name,
			params.NameCN,
			params.TelM,
			params.TelD,
			params.TelN,
			params.Fax,
			params.Email,
			params.CallID,
		})

	if params.CallID != "" {
		_, err := db.Exec(query, params.WrapupCode, params.Title, params.Name, params.NameCN, params.TelM, params.TelD, params.TelN, params.Fax, params.Email, params.CallID)

		if err != nil {
			log.Fatal("Update db error : " + err.Error())
		}

		return err
	} else {
		log.Fatal("call_id is null, can't update table")
	}

	return nil
}

func InsertCallInfo(params datastruct.CallInfo) error {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "INSERT INTO epd_call_info_uat VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22)  "

	if params.CallID != "" {
		_, err := db.Exec(query, params.CallID, params.CallDateTime, params.DIR, params.Agent, params.CallerID, params.CaseID, params.Title, params.NameCN, params.TelM, params.TelN, params.TelD, params.Fax, params.Email, params.ACDGroup, params.Language, params.CaseIDOld, params.Name, params.Media, params.WrapupCode, "", "", "")

		if err != nil {
			log.Fatal("Insert db error : " + err.Error())
		}

		return err
	} else {
		log.Fatal("call_id is null, can't insert into table")
	}

	return nil
}

func UpdateCallInfoByCallID(params datastruct.CallInfo) error {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "UPDATE epd_call_info_uat SET title = $1, language=$2, name=$3, name_cn=$4, tel_m=$5, tel_d=$6, tel_n=$7, fax=$8, email=$9, wrapup_code=$10 WHERE call_id = $11  "

	if params.CallID != "" {
		_, err := db.Exec(query, params.Title, params.Language, params.Name, params.NameCN, params.TelM, params.TelD, params.TelN, params.Fax, params.Email, params.WrapupCode, params.CallID)

		if err != nil {
			log.Fatal("Update db error : " + err.Error())
		}

		return err
	} else {
		log.Fatal("call_id is null, can't update table")
	}

	return nil
}

func UpdateCaseID(callid string, caseID string, title string, name string, name_cn string, tel_d string, tel_n string, tel_m string, fax string, email string) error {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "UPDATE epd_call_info_uat SET "

	if caseID != "" {
		// query += " case_id = '" + caseID + "',"
		query += " case_id = CASE WHEN (case_id IS NULL or case_id = '') THEN '" + caseID + "' ELSE case_id END,"
		query += " case_id_2nd = CASE WHEN (case_id IS NOT NULL AND case_id <> '' AND (case_id_2nd IS NULL OR case_id_2nd = '')) THEN '" + caseID + "' ELSE case_id_2nd END,"
		query += " case_id_3rd = CASE WHEN (case_id IS NOT NULL AND case_id <> '' AND case_id_2nd IS NOT NULL AND case_id_2nd <> '' AND (case_id_3rd IS NULL OR case_id_3rd = '')) THEN '" + caseID + "' ELSE case_id_3rd END,"
		query += " case_id_4th = CASE WHEN (case_id IS NOT NULL AND case_id <> '' AND case_id_2nd IS NOT NULL AND case_id_2nd <> '' AND case_id_3rd IS NOT NULL AND case_id_3rd <> '' AND (case_id_4th IS NULL OR case_id_4th = '')) THEN '" + caseID + "' ELSE case_id_4th END,"
	}

	if title != "" {
		query += " title = '" + title + "',"
	}

	if name != "" {
		query += " name = '" + name + "',"
	}

	if name_cn != "" {
		query += " name_cn = N'" + name_cn + "',"
	}

	if tel_d != "" {
		query += " tel_d = '" + tel_d + "',"
	}

	if tel_n != "" {
		query += " tel_n = '" + tel_n + "',"
	}

	if tel_m != "" {
		query += " tel_m = '" + tel_m + "',"
	}

	if fax != "" {
		query += " fax = '" + fax + "',"
	}

	if email != "" {
		query += " email = '" + email + "',"
	}

	query = strings.TrimRight(query, ",")

	if callid != "" {
		query += " WHERE call_id = '" + callid + "'"
		if caseID != "" {
			query += " AND (case_id IS NULL OR case_id_2nd IS NULL OR case_id_3rd IS NULL OR case_id_4th IS NULL OR case_id = '' OR case_id_2nd = '' OR case_id_3rd = '' OR case_id_4th = '')"
		}
		log.Println("SQL statement : " + query)
		_, err := db.Exec(query)

		if err != nil {
			log.Fatal("Update db error : " + err.Error())
		}

		return err
	} else {
		log.Fatal("call_id is null, can't update table")
	}

	return nil
}

func Close() error {
	return db.Close()
}

func DissociateCase(caseID string) error {
	// rows, err := db.Query("SELECT * FROM epd_call_info")

	// 构建 SQL 查询
	query := "UPDATE epd_call_info_uat SET  case_id_old = $1, case_id = '' WHERE case_id = $1  "
	log.Println("SQL statement : " + query)
	if caseID != "" {
		_, err := db.Exec(query, caseID)

		if err != nil {
			log.Fatal("Update db error : " + err.Error())
		}

		return err
	} else {
		log.Fatal("case_id is null, can't update table")
	}

	return nil
}
