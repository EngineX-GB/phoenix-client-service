package util

import (
	"fmt"
	"phoenix-client-service/model"
	"strconv"
	"strings"
)

func GetClientsAvailableToday(searchRequest model.SearchRequest) string {
	var stringBuilder strings.Builder
	if searchRequest.Username != "" {
		stringBuilder.WriteString(" AND c.username like '%" + searchRequest.Username + "%'")
	}
	if searchRequest.UserId != "" {
		stringBuilder.WriteString(" AND c.user_Id = '" + searchRequest.UserId + "'")
	}
	if searchRequest.Nationality != "" {
		stringBuilder.WriteString(" AND c.nationality = '" + searchRequest.Nationality + "'")
	}
	if searchRequest.Region != "" {
		stringBuilder.WriteString(" AND c.region = '" + searchRequest.Region + "'")
	}
	conditionalClause := stringBuilder.String()
	return "SELECT c.oid, c.username, c.nationality, c.ethnicity, c.location, c.rating, " +
		"c.age, c.rate_15_min, c.rate_30_min, c.rate_45_min, c.rate_1_hour, c.rate_1_50_hour, c.rate_2_hour, c.rate_2_50_hour, " +
		"c.rate_3_hour, c.rate_3_50_hour, c.rate_4_hour, c.rate_overnight, c.diff_1_hour, c.telephone, c.user_id, c.region, c.member_since, " +
		"c.height, c.dress_size, c.hair_colour, c.eye_colour, " +
		"ca.minimum_charge, ca.maximum_charge, ca.number_of_days_in_service, ca.percentage_available, ca.total_regions_travelled, ca.previously_serviced_bb " +
		"FROM tbl_client c " +
		"INNER JOIN tbl_client_analytics ca ON ca.user_id = c.user_id " +
		"where date(c.refresh_time) = date(now())" + conditionalClause
}

func GetClientTrackerChanges(userId string) string {
	return "select oid, username, user_id, field_value, old_value, new_value, record_datetime from vw_view_client_changes"
}

func GetFeedbackData(userId string, offsetId int64, pageDirection string) string {
	var directionChar = ">"
	if pageDirection == "FORWARD" {
		directionChar = "<"
	}
	return "select id, by_username, rating_date, rating, disputed, feedback, feedback_response from tbl_feedback_v2 where rating_type = 'Escort Booking' and user_id = " + userId + " and id " + directionChar + " " + strconv.FormatInt(offsetId, 10) + " ORDER BY id DESC LIMIT 10"
}

// write query to add a new watchlist entry -> error when the entry exists
func AddEntryToWatchList(userId string) string {
	return "insert into tbl_client_watchlist (user_id) values ('" + userId + "')"
}

// write a query to remove an existing watchlist entry -> error when the entry does not exist
func RemoveEntryFromWatchList(userId string) string {
	return "delete from tbl_client_watchlist where user_id = '" + userId + "'"
}

// write a query to show watchlist entries of clients that are available today
func ShowTodaysWatchList() string {
	return "select user_id, username, nationality, telephone, location, rate_1_hour from vw_todays_watchlist"
}

// write a query to show ALL watchlist entries.
func ShowAllWatchListEntries() string {
	return "select c.user_id, c.username, c.nationality, c.telephone, c.location, c.rate_1_hour from tbl_client c inner join tbl_client_watchlist tcw on c.user_id = tcw.user_id"
}

func DeleteWatchListEntry(userId string) string {
	return "delete from tbl_client_watchlist where user_Id = '" + userId + "'"
}

func SaveOrderEntry() string {
	return "insert into tbl_order (order_reference, user_id, username, location, region, date_of_event, time_of_event, creation_date, modification_date, duration, rate, deductions, surplus, price, status, notes) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
}

func GetAllOrders() string {
	return "select oid, user_id, username, location, region, date_of_event, time_of_event, duration, rate, deductions, surplus, price, status, notes from tbl_order"
}

func GetOrdersByYear(year int) string {
	return "select oid, user_id, username, location, region, date_of_event, time_of_event, duration, rate, deductions, surplus, price, status, notes from tbl_order where year(date_of_event) = " + strconv.Itoa(year) + ""
}

func GenerateOrderRequest(userId string) string {
	return "select user_id, username, location, region, telephone, rate_15_min, rate_30_min, rate_45_min, rate_1_hour, rate_1_50_hour, rate_2_hour, rate_2_50_hour, rate_3_hour, rate_3_50_hour, rate_4_hour, rate_overnight from tbl_client where user_id = '" + userId + "' limit 1"
}

func UpdateOrderStatus() string {
	return "update tbl_order set status = ? where oid = ?"
}

func AddLink() string {
	return "insert into tbl_link (user_id_1, user_id_2, input_type, notes) values (?, ?, ?, ?)"
}

func RemoveLink() string {
	return "delete from tbl_link where user_id_1 = ? and user_id_2 = ?"
}

func GetAllLinks() string {
	return "select user_id_1, user_id_2, input_type, notes from tbl_link"
}

func GetMinMaxIdValuesForFeedbackRecord(userId string) string {
	return "select min(id), max(id) from tbl_feedback_v2 where user_id = " + userId
}

func GetServiceReportHeadlines(userId string) string {
	return fmt.Sprintf(
		"SELECT id, user_id, STR_TO_DATE(meet_date, '%%Y%%m%%d%%H%%i%%s'), report_rating, candidate_description FROM tbl_service_report_v2 WHERE user_id = '%s' ORDER BY id DESC;",
		userId,
	)
}

func GetAllEmailConfigs() string {
	return "SELECT oid, name, hostname, port from tbl_email_config"
}

func GetAllEmailAccounts() string {
	return "SELECT oid, username, password, formal_name, email_config_id FROM tbl_email_account"
}

func UpdateEmailConfig(emailConfig model.SMTPConfig) string {
	return fmt.Sprintf("update tbl_emailconfig set name = '%s', hostname = '%s', port = '%d' where oid = %d", emailConfig.Name, emailConfig.Host, emailConfig.Port, emailConfig.Oid)
}

func UpdateEmailAccount(emailAccount model.EmailAccount) string {
	return fmt.Sprintf("update tbl_email_account set username = '%s', password = '%s', formal_name = '%s', email_config_id = %d where oid = %d", emailAccount.Username, emailAccount.Password, emailAccount.FormalName, emailAccount.SmtpConfigId, emailAccount.Oid)
}

func AddEmailConfig(emailConfig model.SMTPConfig) string {
	return fmt.Sprintf("INSERT INTO tbl_email_config (name, hostname, port) values ('%s', '%s', '%d')", emailConfig.Name, emailConfig.Host, emailConfig.Port)
}

func AddEmailAccount(emailAccount model.EmailAccount) string {
	return fmt.Sprintf("INSERT INTO tbl_email_account (username, password, formal_name, email_config_id) values ('%s','%s','%s', %d)", emailAccount.Username, emailAccount.Password, emailAccount.FormalName, emailAccount.SmtpConfigId)
}

func DeleteEmailConfig(oid int64) string {
	return fmt.Sprintf("DELETE FROM tbl_email_config WHERE oid = %d", oid)
}

func DeleteEmailAccount(oid int64) string {
	return fmt.Sprintf("DELETE FROM tbl_email_account where oid = %d", oid)
}

func GetEmailAccountById(oid int64) string {
	return fmt.Sprintf("SELECT oid, username, password, formal_name, email_config_id FROM tbl_email_account where oid = %d", oid)
}

func GetEmailConfigById(oid int64) string {
	return fmt.Sprintf("SELECT oid, name, hostname, port FROM tbl_email_config where oid = %d", oid)
}

func GetAllOverridesQuery() string {
	return "SELECT o.oid, o.user_id, c.username, o.json FROM tbl_data_override o INNER JOIN tbl_client c ON c.user_id = o.user_id"
}

func GetAllOverridesQueryByUserId(userId string) string {
	return fmt.Sprintf("SELECT o.oid, o.user_id, c.username, o.json FROM tbl_data_override o INNER JOIN tbl_client c ON c.user_id = o.user_id where o.user_id = %s", userId)
}

func GetAllOverridesDataQueryByUserId(userId string) string {
	return fmt.Sprintf("SELECT o.json FROM tbl_data_override o where o.user_id = %s", userId)
}

func AddOverride(userId string, json string) string {
	return fmt.Sprintf("INSERT INTO tbl_data_override (user_id, json) VALUES ('%s', '%s')", userId, json)
}

func DeleteOverrideById(oid int64) string {
	return fmt.Sprintf("DELETE FROM tbl_data_override WHERE oid = %d", oid)
}

func UpdateOverrideById(oid int64, json string) string {
	return fmt.Sprintf("UPDATE tbl_data_override SET json = '%s' WHERE oid = %d", json, oid)
}

func UpdateOverrideByUserId(userId string, json string) string {
	return fmt.Sprintf("UPDATE tbl_data_override SET json = '%s' WHERE user_id = '%s'", json, userId)
}

func DeleteOverrideByUserId(userId string) string {
	return fmt.Sprintf("DELETE FROM tbl_data_override WHERE user_id = '%s'", userId)
}

func GetTelephoneNumberSearchResults(queryStringArg string) string {
	return fmt.Sprintf(`
	select user_id, username, nationality, ethnicity, telephone from tbl_client where telephone like '%s'
	union
	select c.user_id, c.username, c.nationality, c.ethnicity, t.old_value from tbl_client_changes_tracker t
	inner join tbl_client c on c.user_id = t.user_id where t.field_value = 'telephone' and old_value like '%s';
	`, queryStringArg, queryStringArg)
}

func GetHistoricUsernameSearchResults(queryStringArg string) string {
	return fmt.Sprintf(`
	select user_id, username, username, nationality, ethnicity, true as current_username from tbl_client where username like '%s'
	union
	(select c.user_id, t.old_value, c.username, c.nationality, c.ethnicity, false as current_username from tbl_client_changes_tracker t
	inner join tbl_client c on c.user_id = t.user_id where t.field_value = 'username' and old_value like '%s' order by c.username)
	order by 3;
	`, queryStringArg, queryStringArg)
}

func GetUsernameSearchResults(queryStringArg string) string {
	return fmt.Sprintf(`
	select user_id, username, username, nationality, ethnicity, true as current_username from tbl_client where username like '%s'
	order by 3;
	`, queryStringArg)
}
