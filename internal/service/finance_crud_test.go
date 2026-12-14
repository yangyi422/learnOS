package service
import(
"context"
"errors"
"testing"
"gorm.io/gorm"
"learnos/internal/model"
"learnos/internal/repository"
)
func TestFinanceTransactionCRUD(t *testing.T){
 s,db:=financeTestService(t)
 ctx:=context.Background()
 l:=model.FinanceLedger{UserID:1,Name:"test"}
 if err:=db.Create(&l).Error;err!=nil{t.Fatal(err)}
 in:=FinanceTransactionInput{OccurredAt:"2026-01-01 12:30",Kind:"支出",Amount:"28.50",Category:"午餐",Tags:[]string{"工作","工作"}}
 for _,bad:=range []string{"0","-0.00","1.234","1e2",""}{
 v:=in;v.Amount=bad
 if _,err:=s.CreateTransaction(ctx,1,l.ID,v);err!=ErrFinanceInput{t.Fatal(bad,err)}
 }
 for _,field:=range []string{"category","time","currency","kind"}{
 v:=in
 switch field{case "category":v.Category=" ";case "time":v.OccurredAt="2026-02-30";case "currency":v.Currency="usd";case "kind":v.Kind="other"}
 if _,err:=s.CreateTransaction(ctx,1,l.ID,v);err!=ErrFinanceInput{t.Fatal(field,err)}
 }
 a,err:=s.CreateTransaction(ctx,1,l.ID,in)
 if err!=nil||a.Source!="手工记账"||a.Raw["来源"]!=a.Source||a.Currency!="CNY"||a.OccurredAt!="2026-01-01 12:30:00"||len(a.Tags)!=1{t.Fatal(a,err)}
 check:=func(rev uint,count int,expense,income int64){
 t.Helper()
 ledger,e:=s.repo.Ledger(ctx,1,l.ID)
 if e!=nil||ledger.Revision!=rev{t.Fatal(ledger,e)}
 f:=FinanceFilter{Page:1,PageSize:10,Currency:"CNY"}
 sum,e:=s.Summary(ctx,1,l.ID,f)
 if e!=nil||sum.Count!=count||sum.Expense!=expense||sum.Income!=income{t.Fatal(sum,e)}
 page,e:=s.Transactions(ctx,1,l.ID,f)
 if e!=nil||page.Total!=count||len(page.Items)!=count||count>0&&page.Items[0].Source!="手工记账"{t.Fatal(page,e)}
 }
 _,ec:=s.CreateTransaction(ctx,2,l.ID,in)
 _,eu:=s.UpdateTransaction(ctx,2,l.ID,a.ID,in)
 for _,e:=range []error{ec,eu,s.DeleteTransaction(ctx,2,l.ID,a.ID),s.DeleteTransaction(ctx,1,l.ID,a.ID+1)}{if !errors.Is(e,gorm.ErrRecordNotFound){t.Fatal(e)}}
 check(1,1,2850,0)
 in.Kind,in.Amount,in.Account,in.Tags="income","-10.00","现金",nil
 b,err:=s.UpdateTransaction(ctx,1,l.ID,a.ID,in)
 if err!=nil||b.ExternalID!=a.ExternalID||b.Raw["来源"]!=a.Source||b.Raw["类型"]!="收入"||b.Raw["账户1"]!="现金"||b.ContentHash!=hashFinance([]byte(b.RawJSON))||len(b.Tags)!=0{t.Fatal(b,err)}
 check(2,1,0,-1000)
 if err=s.DeleteTransaction(ctx,1,l.ID,a.ID);err!=nil{t.Fatal(err)}
 check(3,0,0,0)
 if _,err=s.Transaction(ctx,1,l.ID,a.ID);!errors.Is(err,gorm.ErrRecordNotFound){t.Fatal(err)}
}

func TestFinanceCRUDImportProtection(t *testing.T){
 s,db:=financeTestService(t)
 ctx:=context.Background()
 in:=FinancePreviewInput{LedgerName:"custom",Complete:true,From:"2026-01-01",To:"2026-01-31"}
 preview:=func(id string)model.FinanceBatch{
 p,e:=s.Preview(ctx,1,in,financeCSV(financeRow(id,"2026-01-01","收入","1","工资","","","")))
 if e!=nil||p.Batch==nil||p.Batch.Missing!=0{t.Fatal(p,e)}
 return *p.Batch
 }
 l:=model.FinanceLedger{UserID:1,Name:in.LedgerName}
 if err:=db.Create(&l).Error;err!=nil{t.Fatal(err)}
 input:=FinanceTransactionInput{OccurredAt:"2026-01-01",Kind:"transfer",Amount:"10"}
 a,e:=s.CreateTransaction(ctx,1,l.ID,input)
 if e!=nil{t.Fatal(e)}
 sync:=model.FinanceTransaction{ExternalID:"sync_test",LedgerID:l.ID,OccurredAt:a.OccurredAt,RawJSON:`{"来源":"旧来源","账户2":"保留"}`,TagsJSON:"[]"}
 if e=db.Create(&sync).Error;e!=nil{t.Fatal(e)}
 v,e:=s.UpdateTransaction(ctx,1,l.ID,sync.ID,input)
 if e!=nil||v.Source!="iOS快捷指令"||v.Raw["来源"]!="旧来源"||v.Raw["账户2"]!="保留"{t.Fatal(v,e)}
 for _,id:=range []string{a.ExternalID,sync.ExternalID}{
 if _,e=s.Import(ctx,1,preview(id).ID,true,true,true);!errors.Is(e,repository.ErrFinanceConflict){t.Fatal(id,e)}
 }
 batch,e:=s.Import(ctx,1,preview("csv").ID,true,true,true)
 if e!=nil||batch.Removed!=0{t.Fatal(batch,e)}
 rows,e:=s.repo.Transactions(ctx,1,l.ID)
 if e!=nil||len(rows)!=3{t.Fatal(rows,e)}
 for _,row:=range rows{if row.ExternalID=="csv"{
 updated,e:=s.UpdateTransaction(ctx,1,l.ID,row.ID,input)
 if e!=nil||updated.Source!="钱迹"||updated.BatchID!=batch.ID||updated.ExternalID!="csv"{t.Fatal(updated,e)}
 }}
}