-- the orders of each customer this year
select c.name, count(*) as orders, sum(o.total) as spent
from customers c
join orders o on o.customer_id = c.id
where o.placed >= date '2026-01-01'
group by c.name
order by spent desc
limit 10;
