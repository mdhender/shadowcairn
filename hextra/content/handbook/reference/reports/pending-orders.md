---
title: "Pending Orders"
weight: 80
---

<!--
source: examrpts/order_to_be_executed.pdf (English 2002), examrpts/html/Mys-Game010-Turn012-rpt_player_order_to_be_executeda.htm, examrpts/public_play_position_01/turn000 ("No Orders"); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("orders being executed") and Fill_Report_Table case ttmp_rpt_order_to_be_executed; mstd_report (Modules_2008_01_12_00) Show_Order_to_be_Executed; morg_player_report_std (Modules_2004_11_25_00) Show_Player_Order_Execution_Status; tfix_order_execution_status and tfix_user_error_type in myr_nm_2008.sqlite; morg_player_order_execution (Modules_2008_02_02_00) accumulates dd_no_of_preparation_days.
-->

The report "Status - Orders To Execute" lists your orders that are still waiting to run, or running, on the current game date.
Use it to check that the orders you sent in are queued, and to see which ones have failed and will be tried again.
[Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md" >}}) explains dates, retries and repeats.

## When you get it

Every turn.
If you have no orders waiting, it says "No Orders".

## Which orders it lists

An order is listed while it:

- is waiting for its first attempt;
- has begun but is not finished, such as an order with preparation days;
- has failed and still has retries left;
- has been carried out and still has repeats left.

Orders that are finished for good, revoked, or stopped by a system error are not listed.
Their results are in the [event report]({{< relref "events.md" >}}).

## Columns

| Column | What it shows |
|---|---|
| Order No. | The order's number in the game. |
| Report No. | The Report ID of the event about this order in the event report, or 0 if there is none yet. |
| Status | Where the order stands (see below). |
| Game Date | The date the order is set for, such as `06-Ice moon-501`. |
| Order Line | The order as you wrote it, with any condition. |
| Retries Left | How many more times it will be tried if it fails. |
| Repeats Left | How many more times it will be carried out after it succeeds. |
| urgent? | Whether the order is urgent. |
| Line Cost | What the line counts as, in orders, as in the compilation report's "no. of orders". |
| Preparation Days | The days of preparation spent on it so far. |
| Compile Report Line | The line number of the order in its compilation report. |

<!-- source: dd_line_cost, dd_no_of_preparation_days (accumulated in Execute_Order), dl_compilation_report_line_number; example: spy line 023 in the compilation report shows Compile Report Line 23. -->

## Status

| Status | Meaning |
|---|---|
| pending first execution attempt | The order has not been tried yet. |
| execution begun | The order is under way, and will finish on a later day. |
| user error | The order could not be carried out, and will be tried again. |
| executed with negative result | Carried out without success; repeats are left. |
| executed with 50% positive result | Carried out with partial success; repeats are left. |
| executed with positive result | Carried out with success; repeats are left. |

When an order failed through a user error, the report gives the reason instead of "user error":

| Reason | Meaning |
|---|---|
| not enough time | The executor had no time left that day. |
| not controlling acting game object | You don't control the executor. |
| no or wrong target | The target is missing or not valid. |
| wrong location | The executor is not where the order needs it to be. |
| no or unknown user error type | The reason is not known. |

<!-- source: tfix_order_execution_status, shortened at " -" by Shorten_Player_Order_Execution_Status; tfix_user_error_type. The 2002 examples print "user error" and "execution begun"; the user error types come from the 2004 code. -->

To cancel a waiting order, use [revoke_orders]({{< relref "/handbook/reference/orders/revoke-orders.md" >}}).

## Sample

```text
                     Status - Orders To Execute
Order Report Status     Game Date        Order Line                  Retries Repeats urgent? Line Preparation Compile
No.   No.                                                            Left    Left            Cost Days        Report Line
 991      0 execution   06-Ice moon-501  spy("c#124","b#789",2,,,,$GENERAL,$CONTENTS)
              begun                                                        0       0            1           1          23
 783   2853 user error  17-Snow moon-501 move("g#456","881111")            3       0            1           0           8
```

The spy order has spent one day of preparation and goes on.
The move failed, and will be tried up to three more times; event 2853 in the event report says what went wrong.
