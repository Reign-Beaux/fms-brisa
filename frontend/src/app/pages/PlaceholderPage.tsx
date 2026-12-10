import { useParams } from 'react-router-dom'
import styles from './PlaceholderPage.module.scss'
export function PlaceholderPage({ title }: { title: string }) { const { id } = useParams(); return <section className={styles.page}><h1>{title}</h1>{id !== undefined && <p>{id}</p>}</section> }
